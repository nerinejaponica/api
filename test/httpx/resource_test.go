package httpx_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/test/fixture"
)

var (
	errLocked    = errors.New("locked")
	errPublished = errors.New("published")
)

func TestNotFound_AnswersFourOhFourWithTheCode(t *testing.T) {
	rule := httpx.NotFound(fixture.ErrMissing, "Lagu tidak ditemukan.")

	if rule.Err != fixture.ErrMissing || rule.Status != http.StatusNotFound || rule.Code != "not_found" || rule.Message != "Lagu tidak ditemukan." {
		t.Errorf("rule = %+v, want a 404 not_found rule", rule)
	}
}

func TestConflict_AnswersFourOhNineWithTheCode(t *testing.T) {
	rule := httpx.Conflict(errPublished, "song_published", "Lagu masih published.")

	if rule.Err != errPublished || rule.Status != http.StatusConflict || rule.Code != "song_published" {
		t.Errorf("rule = %+v, want a 409 song_published rule", rule)
	}
}

// publicRouter BUILDS PUBLIC ROUTES ON TOP OF FAKE SERVICE CALLS
func publicRouter(bySlug func(context.Context, string) (item, error)) http.Handler {
	list := func(context.Context, httpx.Page) (httpx.ListResponse[item], error) {
		return httpx.ListResponse[item]{Data: []item{{ID: 1}}}, nil
	}
	return httpx.PublicRoutes(list, bySlug, httpx.NotFound(fixture.ErrMissing, "tidak ada"))
}

// send SENDS ONE REQUEST WITH AN OPTIONAL JSON BODY AND RETURNS THE RECORDED RESPONSE
func send(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
	return rec
}

func TestPublicRoutes_ListWritesThePage(t *testing.T) {
	h := publicRouter(func(context.Context, string) (item, error) { return item{}, nil })

	rec := send(h, http.MethodGet, "/", "")

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data"`) {
		t.Errorf("status = %d body = %s, want 200 with data", rec.Code, rec.Body.String())
	}
}

func TestPublicRoutes_DetailPassesTheSlug(t *testing.T) {
	var asked string
	h := publicRouter(func(_ context.Context, slug string) (item, error) {
		asked = slug
		return item{ID: 3}, nil
	})

	rec := send(h, http.MethodGet, "/belajar-keigo", "")

	if rec.Code != http.StatusOK || asked != "belajar-keigo" {
		t.Errorf("status = %d slug = %q, want 200 for belajar-keigo", rec.Code, asked)
	}
}

func TestPublicRoutes_UnknownSlugIsNotFound(t *testing.T) {
	h := publicRouter(func(context.Context, string) (item, error) { return item{}, fixture.ErrMissing })

	rec := send(h, http.MethodGet, "/nope", "")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestPublicRoutes_OtherErrorIsInternalError(t *testing.T) {
	h := publicRouter(func(context.Context, string) (item, error) { return item{}, errors.New("connection lost") })

	rec := send(h, http.MethodGet, "/nope", "")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestPublicRoutes_WritingIsNotAllowed(t *testing.T) {
	h := publicRouter(func(context.Context, string) (item, error) { return item{}, nil })

	rec := send(h, http.MethodPost, "/", `{}`)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

// adminRouter BUILDS ADMIN ROUTES ON TOP OF FAKE SERVICE CALLS THAT RETURN err
func adminRouter(err error) http.Handler {
	return httpx.Admin[checkedBody, *checkedBody, item, item, item]{
		Invalid:   "Data tidak valid.",
		Default:   fillName,
		Slug:      func(b checkedBody) string { return b.Name },
		NotFound:  httpx.NotFound(fixture.ErrMissing, "tidak ada"),
		Published: httpx.Conflict(errPublished, "published", "masih published"),
		Taken:     httpx.Conflict(fixture.ErrTaken, "slug_taken", "dipakai"),
		Locked:    httpx.Conflict(errLocked, "slug_locked", "terkunci"),
		List: func(context.Context, httpx.Page) (httpx.ListResponse[item], error) {
			return httpx.ListResponse[item]{Data: []item{{ID: 1}}}, err
		},
		Get:    func(_ context.Context, id int64) (item, error) { return item{ID: id}, err },
		Create: func(context.Context, checkedBody) (item, error) { return item{ID: 1}, err },
		Update: func(_ context.Context, id int64, _ checkedBody) (item, error) { return item{ID: id}, err },
		Delete: func(context.Context, int64) error { return err },
	}.Routes()
}

func TestAdminRoutes_SuccessAnswersEachRoute(t *testing.T) {
	h := adminRouter(nil)
	cases := []struct {
		method, target, body string
		want                 int
	}{
		{http.MethodGet, "/", "", http.StatusOK},
		{http.MethodGet, "/5", "", http.StatusOK},
		{http.MethodPost, "/", `{"name":"a"}`, http.StatusCreated},
		{http.MethodPut, "/5", `{"name":"a"}`, http.StatusOK},
		{http.MethodDelete, "/5", "", http.StatusNoContent},
	}

	for _, c := range cases {
		if rec := send(h, c.method, c.target, c.body); rec.Code != c.want {
			t.Errorf("%s %s = %d, want %d", c.method, c.target, rec.Code, c.want)
		}
	}
}

func TestAdminRoutes_CreateFillsTheDefaultBeforeChecking(t *testing.T) {
	h := adminRouter(nil)

	rec := send(h, http.MethodPost, "/", `{}`)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201 because the default fills the blank name", rec.Code)
	}
}

func TestAdminRoutes_UpdateDoesNotFillTheDefault(t *testing.T) {
	h := adminRouter(nil)

	rec := send(h, http.MethodPut, "/5", `{}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422 because an update gets no default", rec.Code)
	}
}

func TestAdminRoutes_CreateConflictShowsTheSlug(t *testing.T) {
	h := adminRouter(fixture.ErrTaken)

	rec := send(h, http.MethodPost, "/", `{"name":"belajar-keigo"}`)

	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), `"details":{"slug":"belajar-keigo"}`) {
		t.Errorf("status = %d body = %s, want 409 with the slug", rec.Code, rec.Body.String())
	}
}

func TestAdminRoutes_UpdateKnownErrorsUseTheirRules(t *testing.T) {
	cases := map[error]string{fixture.ErrMissing: "not_found", errLocked: "slug_locked", fixture.ErrTaken: "slug_taken"}

	for err, code := range cases {
		rec := send(adminRouter(err), http.MethodPut, "/5", `{"name":"belajar-keigo"}`)
		if !strings.Contains(rec.Body.String(), `"code":"`+code+`"`) {
			t.Errorf("error %v: body = %s, want code %s", err, rec.Body.String(), code)
		}
	}
}

func TestAdminRoutes_DeleteKnownErrorsUseTheirRules(t *testing.T) {
	cases := map[error]int{errPublished: http.StatusConflict, fixture.ErrMissing: http.StatusNotFound}

	for err, want := range cases {
		if rec := send(adminRouter(err), http.MethodDelete, "/5", ""); rec.Code != want {
			t.Errorf("error %v: status = %d, want %d", err, rec.Code, want)
		}
	}
}

func TestAdminRoutes_ReadErrorsAreInternalErrors(t *testing.T) {
	h := adminRouter(errors.New("connection lost"))

	for _, target := range []string{"/", "/5"} {
		if rec := send(h, http.MethodGet, target, ""); rec.Code != http.StatusInternalServerError {
			t.Errorf("GET %s = %d, want 500", target, rec.Code)
		}
	}
}

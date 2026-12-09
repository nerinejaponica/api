package httpx_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/test/fixture"
)

// saveBody IS A REQUEST BODY THAT TRIMS ITSELF
type saveBody struct {
	Name string `json:"name"`
}

func (b *saveBody) Normalize() { b.Name = strings.TrimSpace(b.Name) }

func TestDecodeSave_DecodesAndNormalizesBody(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"  Keigo "}`))

	got, ok := httpx.DecodeSave[saveBody](rec, req)

	if !ok || got.Name != "Keigo" {
		t.Errorf("got %+v ok = %v, want the trimmed name", got, ok)
	}
}

func TestDecodeSave_InvalidJSONIsBadRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{not json`))

	_, ok := httpx.DecodeSave[saveBody](rec, req)

	if ok || rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"code":"invalid_json"`) {
		t.Errorf("ok = %v status = %d body = %s, want 400 invalid_json", ok, rec.Code, rec.Body.String())
	}
}

func TestDecodeSave_UnknownFieldIsBadRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"foo":"bar"}`))

	_, ok := httpx.DecodeSave[saveBody](rec, req)

	if ok || rec.Code != http.StatusBadRequest {
		t.Errorf("ok = %v status = %d, want 400", ok, rec.Code)
	}
}

func TestInvalid_NoErrorsWritesNothing(t *testing.T) {
	rec := httptest.NewRecorder()

	answered := httpx.Invalid(rec, "Data tidak valid.", map[string]string{})

	if answered || rec.Body.Len() != 0 {
		t.Errorf("answered = %v body = %q, want nothing written", answered, rec.Body.String())
	}
}

func TestInvalid_ErrorsAreUnprocessableWithDetails(t *testing.T) {
	rec := httptest.NewRecorder()

	answered := httpx.Invalid(rec, "Data tidak valid.", map[string]string{"slug": "salah"})

	if !answered || rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("answered = %v status = %d, want 422", answered, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"code":"validation_failed"`) || !strings.Contains(rec.Body.String(), `"slug":"salah"`) {
		t.Errorf("body = %s, want validation_failed with the slug error", rec.Body.String())
	}
}

// serveByID SENDS A GET TO /{id} OF A ROUTER THAT USES ServeByID
func serveByID(target string, get func(context.Context, int64) (item, error)) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Get("/{id}", func(w http.ResponseWriter, req *http.Request) {
		httpx.ServeByID(w, req, get, httpx.ErrorRule{Err: fixture.ErrMissing, Status: http.StatusNotFound, Code: "not_found", Message: "tidak ada"})
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestServeByID_WritesTheRow(t *testing.T) {
	var asked int64

	rec := serveByID("/7", func(_ context.Context, id int64) (item, error) {
		asked = id
		return item{ID: id}, nil
	})

	if rec.Code != http.StatusOK || asked != 7 {
		t.Errorf("status = %d id = %d, want 200 for id 7", rec.Code, asked)
	}
}

func TestServeByID_InvalidIDIsBadRequestAndSkipsGet(t *testing.T) {
	called := false

	rec := serveByID("/abc", func(context.Context, int64) (item, error) {
		called = true
		return item{}, nil
	})

	if rec.Code != http.StatusBadRequest || called {
		t.Errorf("status = %d called = %v, want 400 without a fetch", rec.Code, called)
	}
}

func TestServeByID_KnownErrorUsesItsRule(t *testing.T) {
	rec := serveByID("/7", func(context.Context, int64) (item, error) { return item{}, fixture.ErrMissing })

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestServeByID_UnknownErrorIsInternalError(t *testing.T) {
	rec := serveByID("/7", func(context.Context, int64) (item, error) { return item{}, errors.New("connection lost") })

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

// checkedBody IS A REQUEST BODY THAT TRIMS AND CHECKS ITSELF
type checkedBody struct {
	Name string `json:"name"`
}

func (b *checkedBody) Normalize() { b.Name = strings.TrimSpace(b.Name) }

func (b checkedBody) Validate() map[string]string {
	if b.Name == "" {
		return map[string]string{"name": "wajib diisi"}
	}
	return map[string]string{}
}

// serveUpdate SENDS A PUT WITH A JSON BODY TO /{id} OF A ROUTER THAT USES ServeUpdate
func serveUpdate(target, body string, update func(context.Context, int64, checkedBody) (item, error)) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Put("/{id}", func(w http.ResponseWriter, req *http.Request) {
		httpx.ServeUpdate[checkedBody](w, req, "Data tidak valid.", update, func(checkedBody) []httpx.ErrorRule {
			return rules()[:1]
		})
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, target, strings.NewReader(body)))
	return rec
}

func TestServeUpdate_UpdatesWithNormalizedBodyAndWritesTheRow(t *testing.T) {
	var gotID int64
	var gotBody checkedBody

	rec := serveUpdate("/7", `{"name":"  Keigo "}`, func(_ context.Context, id int64, b checkedBody) (item, error) {
		gotID, gotBody = id, b
		return item{ID: id}, nil
	})

	if rec.Code != http.StatusOK || gotID != 7 || gotBody.Name != "Keigo" {
		t.Errorf("status = %d id = %d body = %+v, want 200 for id 7 with the trimmed name", rec.Code, gotID, gotBody)
	}
}

func TestServeUpdate_InvalidIDSkipsUpdate(t *testing.T) {
	called := false

	rec := serveUpdate("/abc", `{"name":"a"}`, func(context.Context, int64, checkedBody) (item, error) {
		called = true
		return item{}, nil
	})

	if rec.Code != http.StatusBadRequest || called {
		t.Errorf("status = %d called = %v, want 400 without an update", rec.Code, called)
	}
}

func TestServeUpdate_InvalidJSONSkipsUpdate(t *testing.T) {
	called := false

	rec := serveUpdate("/7", `{not json`, func(context.Context, int64, checkedBody) (item, error) {
		called = true
		return item{}, nil
	})

	if rec.Code != http.StatusBadRequest || called {
		t.Errorf("status = %d called = %v, want 400 without an update", rec.Code, called)
	}
}

func TestServeUpdate_InvalidFieldsAreUnprocessableAndSkipUpdate(t *testing.T) {
	called := false

	rec := serveUpdate("/7", `{"name":"  "}`, func(context.Context, int64, checkedBody) (item, error) {
		called = true
		return item{}, nil
	})

	if rec.Code != http.StatusUnprocessableEntity || called {
		t.Errorf("status = %d called = %v, want 422 without an update", rec.Code, called)
	}
}

func TestServeUpdate_KnownErrorUsesItsRule(t *testing.T) {
	rec := serveUpdate("/7", `{"name":"a"}`, func(context.Context, int64, checkedBody) (item, error) { return item{}, fixture.ErrMissing })

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestServeUpdate_UnknownErrorIsInternalError(t *testing.T) {
	rec := serveUpdate("/7", `{"name":"a"}`, func(context.Context, int64, checkedBody) (item, error) {
		return item{}, errors.New("connection lost")
	})

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

// serveDelete SENDS A DELETE TO /{id} OF A ROUTER THAT USES ServeDelete
func serveDelete(target string, del func(context.Context, int64) error) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Delete("/{id}", func(w http.ResponseWriter, req *http.Request) {
		httpx.ServeDelete(w, req, del, rules()...)
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, target, nil))
	return rec
}

func TestServeDelete_DeletedRowIsNoContent(t *testing.T) {
	var asked int64

	rec := serveDelete("/7", func(_ context.Context, id int64) error {
		asked = id
		return nil
	})

	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || asked != 7 {
		t.Errorf("status = %d body = %q id = %d, want 204 without a body for id 7", rec.Code, rec.Body.String(), asked)
	}
}

func TestServeDelete_InvalidIDSkipsDelete(t *testing.T) {
	called := false

	rec := serveDelete("/abc", func(context.Context, int64) error {
		called = true
		return nil
	})

	if rec.Code != http.StatusBadRequest || called {
		t.Errorf("status = %d called = %v, want 400 without a delete", rec.Code, called)
	}
}

func TestServeDelete_KnownErrorUsesItsRule(t *testing.T) {
	rec := serveDelete("/7", func(context.Context, int64) error { return fixture.ErrTaken })

	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rec.Code)
	}
}

func TestServeDelete_UnknownErrorIsInternalError(t *testing.T) {
	rec := serveDelete("/7", func(context.Context, int64) error { return errors.New("connection lost") })

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

// fillName GIVES A BLANK NAME A DEFAULT
func fillName(b *checkedBody) {
	if b.Name == "" {
		b.Name = "bawaan"
	}
}

// keepAsSent LEAVES THE BODY AS IT WAS SENT
func keepAsSent(*checkedBody) {}

// serveCreate SENDS A POST WITH A JSON BODY TO A ROUTER THAT USES ServeCreate
func serveCreate(body string, prepare func(*checkedBody), create func(context.Context, checkedBody) (item, error)) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Post("/", func(w http.ResponseWriter, req *http.Request) {
		httpx.ServeCreate[checkedBody](w, req, "Data tidak valid.", prepare, create, func(checkedBody) []httpx.ErrorRule {
			return rules()[1:]
		})
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return rec
}

func TestServeCreate_CreatesWithDefaultsAndWritesCreated(t *testing.T) {
	var got checkedBody

	rec := serveCreate(`{}`, fillName, func(_ context.Context, b checkedBody) (item, error) {
		got = b
		return item{ID: 1}, nil
	})

	if rec.Code != http.StatusCreated || got.Name != "bawaan" {
		t.Errorf("status = %d body = %+v, want 201 with the default name", rec.Code, got)
	}
}

func TestServeCreate_InvalidJSONSkipsCreate(t *testing.T) {
	called := false

	rec := serveCreate(`{not json`, fillName, func(context.Context, checkedBody) (item, error) {
		called = true
		return item{}, nil
	})

	if rec.Code != http.StatusBadRequest || called {
		t.Errorf("status = %d called = %v, want 400 without a create", rec.Code, called)
	}
}

func TestServeCreate_DefaultsAreFilledBeforeValidation(t *testing.T) {
	called := false

	rec := serveCreate(`{"name":"  "}`, fillName, func(context.Context, checkedBody) (item, error) {
		called = true
		return item{}, nil
	})

	if rec.Code != http.StatusCreated || !called {
		t.Errorf("status = %d called = %v, want the default to fix a blank name", rec.Code, called)
	}
}

func TestServeCreate_InvalidFieldsAreUnprocessableAndSkipCreate(t *testing.T) {
	called := false

	rec := serveCreate(`{"name":"  "}`, keepAsSent, func(context.Context, checkedBody) (item, error) {
		called = true
		return item{}, nil
	})

	if rec.Code != http.StatusUnprocessableEntity || called {
		t.Errorf("status = %d called = %v, want 422 without a create", rec.Code, called)
	}
}

func TestServeCreate_KnownErrorUsesItsRule(t *testing.T) {
	rec := serveCreate(`{"name":"a"}`, fillName, func(context.Context, checkedBody) (item, error) { return item{}, fixture.ErrTaken })

	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rec.Code)
	}
}

func TestServeCreate_UnknownErrorIsInternalError(t *testing.T) {
	rec := serveCreate(`{"name":"a"}`, fillName, func(context.Context, checkedBody) (item, error) {
		return item{}, errors.New("connection lost")
	})

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

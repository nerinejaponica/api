package httpx_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/nerinejaponica/api/internal/httpx"
)

const coverBase = "https://pub.r2.dev"

type coverBody struct {
	Name  string  `json:"name"`
	Cover *string `json:"cover_url"`
}

func (b *coverBody) Normalize() { b.Name = strings.TrimSpace(b.Name) }

func (b coverBody) Validate() map[string]string {
	if b.Name == "" {
		return map[string]string{"name": "wajib diisi"}
	}
	return map[string]string{}
}

func coverRouter(base string) http.Handler {
	return httpx.Admin[coverBody, *coverBody, item, item, item]{
		Invalid:   "Data tidak valid.",
		Default:   func(*coverBody) {},
		Slug:      func(b coverBody) string { return b.Name },
		Cover:     func(b coverBody) *string { return b.Cover },
		CoverBase: base,
		Create:    func(context.Context, coverBody) (item, error) { return item{ID: 1}, nil },
		Update:    func(_ context.Context, id int64, _ coverBody) (item, error) { return item{ID: id}, nil },
	}.Routes()
}

func coverDetails(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var body struct {
		Error struct {
			Details map[string]string `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body.Error.Details
}

func TestAdminCover_OutsideStorageIsUnprocessable(t *testing.T) {
	h := coverRouter(coverBase)

	create := send(h, http.MethodPost, "/", `{"name":"a","cover_url":"https://x.test/a.jpg"}`)
	update := send(h, http.MethodPut, "/5", `{"name":"a","cover_url":"https://x.test/a.jpg"}`)

	if create.Code != http.StatusUnprocessableEntity || update.Code != http.StatusUnprocessableEntity {
		t.Fatalf("create = %d update = %d, want 422 for both", create.Code, update.Code)
	}
	if coverDetails(t, create)["cover_url"] == "" || coverDetails(t, update)["cover_url"] == "" {
		t.Errorf("details missing cover_url: %s / %s", create.Body.String(), update.Body.String())
	}
}

func TestAdminCover_UnderStorageIsSaved(t *testing.T) {
	h := coverRouter(coverBase)

	create := send(h, http.MethodPost, "/", `{"name":"a","cover_url":"https://pub.r2.dev/songs/2026/a.jpg"}`)
	update := send(h, http.MethodPut, "/5", `{"name":"a","cover_url":"https://pub.r2.dev/songs/2026/a.jpg"}`)

	if create.Code != http.StatusCreated || update.Code != http.StatusOK {
		t.Errorf("create = %d update = %d, want 201 and 200", create.Code, update.Code)
	}
}

func TestAdminCover_NoCoverIsSaved(t *testing.T) {
	rec := send(coverRouter(coverBase), http.MethodPost, "/", `{"name":"a"}`)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201", rec.Code)
	}
}

func TestAdminCover_EmptyBaseAcceptsAnyURL(t *testing.T) {
	rec := send(coverRouter(""), http.MethodPost, "/", `{"name":"a","cover_url":"https://x.test/a.jpg"}`)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201", rec.Code)
	}
}

func TestAdminCover_UnsetReaderSkipsTheCheck(t *testing.T) {
	h := httpx.Admin[coverBody, *coverBody, item, item, item]{
		Invalid:   "Data tidak valid.",
		Default:   func(*coverBody) {},
		Slug:      func(b coverBody) string { return b.Name },
		CoverBase: coverBase,
		Create:    func(context.Context, coverBody) (item, error) { return item{ID: 1}, nil },
	}.Routes()

	rec := send(h, http.MethodPost, "/", `{"name":"a","cover_url":"https://x.test/a.jpg"}`)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201", rec.Code)
	}
}

func TestServeCreate_ExtraChecksJoinTheFieldErrors(t *testing.T) {
	r := chi.NewRouter()
	r.Post("/", func(w http.ResponseWriter, req *http.Request) {
		httpx.ServeCreate[coverBody](w, req, "Data tidak valid.", func(*coverBody) {},
			func(context.Context, coverBody) (item, error) { return item{}, nil },
			func(coverBody) []httpx.ErrorRule { return nil },
			func(coverBody) map[string]string {
				return map[string]string{"name": "dari check", "cover_url": "salah"}
			},
		)
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":""}`)))

	details := coverDetails(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || details["name"] != "wajib diisi" || details["cover_url"] != "salah" {
		t.Errorf("status = %d details = %v, want the own error kept and the extra one added", rec.Code, details)
	}
}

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
		httpx.ServeByID(w, req, get, httpx.ErrorRule{Err: errMissing, Status: http.StatusNotFound, Code: "not_found", Message: "tidak ada"})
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
	rec := serveByID("/7", func(context.Context, int64) (item, error) { return item{}, errMissing })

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

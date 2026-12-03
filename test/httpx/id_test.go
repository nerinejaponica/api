package httpx_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/nerinejaponica/api/internal/httpx"
)

// serveID RUNS ParseID BEHIND A /{id} ROUTE AND REPORTS WHAT IT RETURNED
func serveID(target string) (id int64, ok bool, rec *httptest.ResponseRecorder) {
	rec = httptest.NewRecorder()
	r := chi.NewRouter()
	r.Get("/{id}", func(w http.ResponseWriter, req *http.Request) {
		id, ok = httpx.ParseID(w, req)
	})
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return id, ok, rec
}

func TestParseID_PositiveNumberIsAccepted(t *testing.T) {
	id, ok, rec := serveID("/42")

	if !ok || id != 42 || rec.Body.Len() != 0 {
		t.Errorf("id=%d ok=%v body=%q, want 42 accepted without a response", id, ok, rec.Body.String())
	}
}

func TestParseID_RejectedValuesWriteBadRequestWithIDDetail(t *testing.T) {
	for _, target := range []string{"/abc", "/0", "/-1", "/1.5", "/99999999999999999999"} {
		id, ok, rec := serveID(target)

		if ok || id != 0 || rec.Code != http.StatusBadRequest {
			t.Errorf("%s: id=%d ok=%v status=%d, want rejected with 400", target, id, ok, rec.Code)
			continue
		}
		var body struct {
			Error struct {
				Code    string            `json:"code"`
				Details map[string]string `json:"details"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: decode body: %v", target, err)
		}
		if body.Error.Code != "invalid_query" || body.Error.Details["id"] == "" {
			t.Errorf("%s: body = %s, want invalid_query with details.id", target, rec.Body.String())
		}
	}
}

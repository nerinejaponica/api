package httpx_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nerinejaponica/api/internal/httpx"
)

func listOnlyCatalog(rows []item) httpx.Catalog[checkedBody, *checkedBody, item] {
	return httpx.Catalog[checkedBody, *checkedBody, item]{
		List: func(context.Context) ([]item, error) { return rows, nil },
	}
}

func TestCatalogRoutes_NilListIsAnEmptyList(t *testing.T) {
	rec := httptest.NewRecorder()

	listOnlyCatalog(nil).Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "{\"data\":[],\"next_cursor\":null}\n" {
		t.Errorf("status = %d body = %q, want 200 with an empty data list", rec.Code, rec.Body.String())
	}
}

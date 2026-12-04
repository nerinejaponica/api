package httpx_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nerinejaponica/api/internal/httpx"
)

func TestMapPage_MapsRowsCutsExtraRowAndBuildsCursor(t *testing.T) {
	rows := []int64{3, 2, 1}

	got := httpx.MapPage(rows, 2,
		func(id int64) item { return item{ID: id} },
		func(i item) httpx.Cursor { return httpx.Cursor{ID: i.ID} })

	if len(got.Data) != 2 || got.Data[0].ID != 3 || got.Data[1].ID != 2 {
		t.Fatalf("data = %+v, want items 3 and 2 only", got.Data)
	}
	if got.NextCursor == nil {
		t.Error("next_cursor = nil, want a cursor because another page exists")
	}
}

func TestMapPage_LastPageHasNoCursor(t *testing.T) {
	got := httpx.MapPage([]int64{1}, 2,
		func(id int64) item { return item{ID: id} },
		func(i item) httpx.Cursor { return httpx.Cursor{ID: i.ID} })

	if len(got.Data) != 1 || got.NextCursor != nil {
		t.Errorf("got %+v, want one item and no cursor", got)
	}
}

func TestServeList_WritesPage(t *testing.T) {
	rec := httptest.NewRecorder()
	var sent httpx.Page

	httpx.ServeList(rec, httptest.NewRequest(http.MethodGet, "/?limit=5", nil),
		func(_ context.Context, p httpx.Page) (httpx.ListResponse[item], error) {
			sent = p
			return httpx.ListResponse[item]{Data: []item{{ID: 1}}}, nil
		})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if sent.Limit != 5 {
		t.Errorf("limit = %d, want 5", sent.Limit)
	}
}

func TestServeList_InvalidQueryIsBadRequestAndSkipsFetch(t *testing.T) {
	rec := httptest.NewRecorder()
	called := false

	httpx.ServeList(rec, httptest.NewRequest(http.MethodGet, "/?limit=0", nil),
		func(context.Context, httpx.Page) (httpx.ListResponse[item], error) {
			called = true
			return httpx.ListResponse[item]{}, nil
		})

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	if called {
		t.Error("fetch was called, want it skipped for an invalid query")
	}
}

func TestServeList_FetchErrorIsInternalError(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.ServeList(rec, httptest.NewRequest(http.MethodGet, "/", nil),
		func(context.Context, httpx.Page) (httpx.ListResponse[item], error) {
			return httpx.ListResponse[item]{}, errors.New("connection lost")
		})

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

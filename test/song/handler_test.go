package song_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/song"
	"github.com/nerinejaponica/api/test/mock"
)

// newHandler BUILDS THE SONG ROUTER ON TOP OF A MOCKED DATABASE
func newHandler(t *testing.T) (http.Handler, *mock.MockQuerier) {
	t.Helper()
	svc, querier := newService(t)
	return song.NewHandler(svc).Routes(), querier
}

// get SENDS ONE GET REQUEST AND RETURNS THE RECORDED RESPONSE
func get(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestHandlerList_ReturnsPublishedSongsWithNextCursor(t *testing.T) {
	h, querier := newHandler(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListPublishedSongs(gomock.Any(), gomock.Any()).Return([]db.ListPublishedSongsRow{
		{ID: 2, Slug: "b", Status: "published", PublishedAt: &at},
		{ID: 1, Slug: "a", Status: "published", PublishedAt: &at},
	}, nil)

	rec := get(h, "/?limit=1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body httpx.ListResponse[song.Response]
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].Slug != "b" {
		t.Errorf("data = %+v, want only song b", body.Data)
	}
	if body.NextCursor == nil {
		t.Error("next_cursor = nil, want a cursor because another page exists")
	}
}

func TestHandlerList_InvalidQueryIsBadRequest(t *testing.T) {
	h, _ := newHandler(t)

	rec := get(h, "/?limit=0&cursor=garbage")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	var body struct {
		Error struct {
			Code    string            `json:"code"`
			Details map[string]string `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Details["limit"] == "" || body.Error.Details["cursor"] == "" {
		t.Errorf("details = %v, want errors for limit and cursor", body.Error.Details)
	}
}

func TestHandlerList_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListPublishedSongs(gomock.Any(), gomock.Any()).Return(nil, errors.New("connection lost"))

	rec := get(h, "/")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerDetail_ReturnsSong(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "izayoi").Return(db.Song{
		ID: 1, Slug: "izayoi", TitleJa: "十六夜", Status: "published",
		Lyrics: json.RawMessage(`{"schemaVersion":1,"stanzas":[]}`),
	}, nil)

	rec := get(h, "/izayoi")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body song.DetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Slug != "izayoi" || body.TitleJA != "十六夜" {
		t.Errorf("body = %+v, want song izayoi", body)
	}
}

func TestHandlerDetail_UnknownSlugIsNotFound(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "missing").Return(db.Song{}, pgx.ErrNoRows)

	rec := get(h, "/missing")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandlerDetail_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "izayoi").Return(db.Song{}, errors.New("connection lost"))

	rec := get(h, "/izayoi")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

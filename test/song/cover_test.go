package song_test

import (
	"net/http"
	"testing"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/song"
)

const storageBase = "https://pub.r2.dev"

func TestHandlerCreate_CoverOutsideStorageIsUnprocessable(t *testing.T) {
	svc, _ := newService(t)
	h := song.NewHandler(svc, storageBase).AdminRoutes()

	rec := post(h, "/", `{"slug":"izayoi","title_ja":"十六夜","cover_url":"https://x.test/a.jpg"}`)

	if rec.Code != http.StatusUnprocessableEntity || errorDetails(t, rec)["cover_url"] == nil {
		t.Errorf("status = %d body = %s, want 422 with details.cover_url", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdate_CoverOutsideStorageIsUnprocessable(t *testing.T) {
	svc, _ := newService(t)
	h := song.NewHandler(svc, storageBase).AdminRoutes()

	rec := put(h, "/3", `{"slug":"izayoi","title_ja":"十六夜","status":"draft","cover_url":"https://x.test/a.jpg"}`)

	if rec.Code != http.StatusUnprocessableEntity || errorDetails(t, rec)["cover_url"] == nil {
		t.Errorf("status = %d body = %s, want 422 with details.cover_url", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_CoverUnderStorageIsSaved(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateSongParams
	expectCreateEcho(querier, &sent)
	h := song.NewHandler(svc, storageBase).AdminRoutes()

	rec := post(h, "/", `{"slug":"izayoi","title_ja":"十六夜","cover_url":"https://pub.r2.dev/songs/2026/a.jpg"}`)

	if rec.Code != http.StatusCreated || sent.CoverUrl.String != "https://pub.r2.dev/songs/2026/a.jpg" {
		t.Errorf("status = %d cover = %q, want 201 with the cover saved", rec.Code, sent.CoverUrl.String)
	}
}

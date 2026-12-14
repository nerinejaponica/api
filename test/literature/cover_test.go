package literature_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/literature"
)

const storageBase = "https://pub.r2.dev"

func TestHandlerCreate_CoverOutsideStorageIsUnprocessable(t *testing.T) {
	svc, _ := newService(t)
	h := literature.NewHandler(svc, storageBase).AdminRoutes()

	rec := post(h, "/", `{"slug":"a","title_ja":"A","cover_url":"https://x.test/a.jpg"}`)

	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(string(decodeError(t, rec).Error.Details), "cover_url") {
		t.Errorf("status = %d body = %s, want 422 with details.cover_url", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdate_CoverOutsideStorageIsUnprocessable(t *testing.T) {
	svc, _ := newService(t)
	h := literature.NewHandler(svc, storageBase).AdminRoutes()

	rec := put(h, "/3", `{"slug":"a","title_ja":"A","status":"draft","cover_url":"https://x.test/a.jpg"}`)

	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(string(decodeError(t, rec).Error.Details), "cover_url") {
		t.Errorf("status = %d body = %s, want 422 with details.cover_url", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_CoverUnderStorageIsSaved(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)
	h := literature.NewHandler(svc, storageBase).AdminRoutes()

	rec := post(h, "/", `{"slug":"a","title_ja":"A","cover_url":"https://pub.r2.dev/literature/2026/a.jpg"}`)

	if rec.Code != http.StatusCreated || sent.CoverUrl.String != "https://pub.r2.dev/literature/2026/a.jpg" {
		t.Errorf("status = %d cover = %q, want 201 with the cover saved", rec.Code, sent.CoverUrl.String)
	}
}

package post_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/post"
)

const storageBase = "https://pub.r2.dev"

func TestHandlerCreate_CoverOutsideStorageIsUnprocessable(t *testing.T) {
	svc, _ := newService(t)
	h := post.NewHandler(svc, storageBase).AdminRoutes()

	rec := sendPost(h, "/", `{"slug":"a","title":"A","cover_url":"https://x.test/a.jpg"}`)

	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(string(decodeError(t, rec).Error.Details), "cover_url") {
		t.Errorf("status = %d body = %s, want 422 with details.cover_url", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdate_CoverOutsideStorageIsUnprocessable(t *testing.T) {
	svc, _ := newService(t)
	h := post.NewHandler(svc, storageBase).AdminRoutes()

	rec := sendPut(h, "/3", `{"slug":"a","title":"A","status":"draft","cover_url":"https://x.test/a.jpg"}`)

	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(string(decodeError(t, rec).Error.Details), "cover_url") {
		t.Errorf("status = %d body = %s, want 422 with details.cover_url", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_CoverUnderStorageIsSaved(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreatePostParams
	expectCreateEcho(querier, &sent)
	h := post.NewHandler(svc, storageBase).AdminRoutes()

	rec := sendPost(h, "/", `{"slug":"a","title":"A","cover_url":"https://pub.r2.dev/posts/2026/a.jpg"}`)

	if rec.Code != http.StatusCreated || sent.CoverUrl.String != "https://pub.r2.dev/posts/2026/a.jpg" {
		t.Errorf("status = %d cover = %q, want 201 with the cover saved", rec.Code, sent.CoverUrl.String)
	}
}

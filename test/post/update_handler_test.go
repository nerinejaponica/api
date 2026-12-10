package post_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/post"
	"github.com/nerinejaponica/api/test/mock"
)

const validPut = `{"slug":"belajar-keigo","title":"Belajar Keigo","status":"draft"}`

// sendPut SENDS ONE PUT REQUEST WITH A JSON BODY AND RETURNS THE RECORDED RESPONSE
func sendPut(h http.Handler, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, target, strings.NewReader(body)))
	return rec
}

// sendDelete SENDS ONE DELETE REQUEST AND RETURNS THE RECORDED RESPONSE
func sendDelete(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, target, nil))
	return rec
}

// expectCurrent MAKES THE MOCKED DATABASE RETURN THE POST THAT IS ABOUT TO BE UPDATED
func expectCurrent(querier *mock.MockQuerier, current db.Post) {
	querier.EXPECT().GetPostByID(gomock.Any(), current.ID).Return(current, nil)
}

func TestHandlerUpdate_ReturnsUpdatedPost(t *testing.T) {
	h, querier := newAdminHandler(t)
	expectNoTags(querier)
	expectCurrent(querier, db.Post{ID: 5, Slug: "belajar-keigo", Status: "draft"})
	var sent db.UpdatePostParams
	expectUpdateEcho(querier, &sent)

	rec := sendPut(h, "/5", `{"slug":"belajar-keigo","title":"Judul Baru","body":"isi","status":"draft"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s, want 200", rec.Code, rec.Body.String())
	}
	var body post.DetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != 5 || body.Title != "Judul Baru" || body.Body != "isi" {
		t.Errorf("body = %+v, want the updated post", body)
	}
}

func TestHandlerUpdate_StatusIsRequired(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendPut(h, "/5", `{"slug":"belajar-keigo","title":"Belajar Keigo"}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	var details map[string]string
	if err := json.Unmarshal(decodeError(t, rec).Error.Details, &details); err != nil || details["status"] == "" {
		t.Errorf("details = %v err = %v, want an error for status", details, err)
	}
}

func TestHandlerUpdate_InvalidIDIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendPut(h, "/abc", validPut)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerUpdate_InvalidJSONIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendPut(h, "/5", `{not json`)

	if rec.Code != http.StatusBadRequest || decodeError(t, rec).Error.Code != "invalid_json" {
		t.Errorf("status = %d body = %s, want 400 invalid_json", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdate_InvalidFieldsAreUnprocessable(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendPut(h, "/5", `{"slug":"Bad Slug","title":"","status":"archived"}`)

	if rec.Code != http.StatusUnprocessableEntity || decodeError(t, rec).Error.Code != "validation_failed" {
		t.Errorf("status = %d body = %s, want 422 validation_failed", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdate_UnknownIDIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{}, pgx.ErrNoRows)

	rec := sendPut(h, "/5", validPut)

	if rec.Code != http.StatusNotFound || decodeError(t, rec).Error.Code != "not_found" {
		t.Errorf("status = %d body = %s, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdate_LockedSlugIsConflictWithTheSlug(t *testing.T) {
	h, querier := newAdminHandler(t)
	first := time.Now()
	expectCurrent(querier, db.Post{ID: 5, Slug: "slug-lama", Status: "published", PublishedAt: &first})

	rec := sendPut(h, "/5", validPut)

	body := decodeError(t, rec)
	if rec.Code != http.StatusConflict || body.Error.Code != "slug_locked" || !strings.Contains(string(body.Error.Details), "belajar-keigo") {
		t.Errorf("status = %d body = %s, want 409 slug_locked with the slug", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdate_SlugTakenIsConflict(t *testing.T) {
	h, querier := newAdminHandler(t)
	expectCurrent(querier, db.Post{ID: 5, Slug: "slug-lama"})
	querier.EXPECT().UpdatePost(gomock.Any(), gomock.Any()).Return(db.Post{}, &pgconn.PgError{Code: "23505"})

	rec := sendPut(h, "/5", validPut)

	if rec.Code != http.StatusConflict || decodeError(t, rec).Error.Code != "slug_taken" {
		t.Errorf("status = %d body = %s, want 409 slug_taken", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdate_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{}, errors.New("connection lost"))

	rec := sendPut(h, "/5", validPut)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerUpdate_PublicRouterHasNoPutRoute(t *testing.T) {
	h, _ := newHandler(t)

	rec := sendPut(h, "/5", validPut)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestHandlerDelete_DraftIsNoContent(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(1), nil)

	rec := sendDelete(h, "/5")

	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("status = %d body = %q, want 204 without a body", rec.Code, rec.Body.String())
	}
}

func TestHandlerDelete_InvalidIDIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendDelete(h, "/abc")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerDelete_UnknownIDIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(0), nil)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{}, pgx.ErrNoRows)

	rec := sendDelete(h, "/5")

	if rec.Code != http.StatusNotFound || decodeError(t, rec).Error.Code != "not_found" {
		t.Errorf("status = %d body = %s, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestHandlerDelete_PublishedPostIsConflict(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(0), nil)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Status: "published"}, nil)

	rec := sendDelete(h, "/5")

	if rec.Code != http.StatusConflict || decodeError(t, rec).Error.Code != "post_published" {
		t.Errorf("status = %d body = %s, want 409 post_published", rec.Code, rec.Body.String())
	}
}

func TestHandlerDelete_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(0), errors.New("connection lost"))

	rec := sendDelete(h, "/5")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerDelete_PublicRouterHasNoDeleteRoute(t *testing.T) {
	h, _ := newHandler(t)

	rec := sendDelete(h, "/5")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

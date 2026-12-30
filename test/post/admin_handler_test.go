package post_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/post"
	"github.com/nerinejaponica/api/test/mock"
)

// newAdminHandler BUILDS THE ADMIN POST ROUTER ON TOP OF A MOCKED DATABASE
func newAdminHandler(t *testing.T) (http.Handler, *mock.MockQuerier) {
	t.Helper()
	svc, querier := newService(t)
	return post.NewHandler(svc, "").AdminRoutes(), querier
}

// sendPost SENDS ONE POST REQUEST WITH A JSON BODY AND RETURNS THE RECORDED RESPONSE
func sendPost(h http.Handler, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, target, strings.NewReader(body)))
	return rec
}

// errorBody IS THE ERROR ENVELOPE OF EVERY FAILED RESPONSE
type errorBody struct {
	Error struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Details json.RawMessage `json:"details"`
	} `json:"error"`
}

// decodeError READS THE ERROR ENVELOPE OF A RESPONSE
func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body
}

func TestHandlerListAdmin_ReturnsDraftAndPublishedWithNextCursor(t *testing.T) {
	h, querier := newAdminHandler(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListAdminPosts(gomock.Any(), gomock.Any()).Return([]db.ListAdminPostsRow{
		{ID: 2, Slug: "draft", Status: "draft"},
		{ID: 1, Slug: "live", Status: "published", PublishedAt: &at},
	}, nil)

	rec := get(h, "/?limit=1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body httpx.ListResponse[post.Response]
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].Slug != "draft" || body.NextCursor == nil {
		t.Errorf("body = %+v, want the draft item and a next cursor", body)
	}
}

func TestHandlerListAdmin_InvalidQueryIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := get(h, "/?limit=51")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerListAdmin_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ListAdminPosts(gomock.Any(), gomock.Any()).Return(nil, errors.New("connection lost"))

	rec := get(h, "/")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerDetailAdmin_ReturnsDraft(t *testing.T) {
	h, querier := newAdminHandler(t)
	expectNoTags(querier)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(4)).Return(db.Post{ID: 4, Slug: "draft", Title: "Draft", Status: "draft"}, nil)

	rec := get(h, "/4")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body post.DetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != 4 || body.Status != "draft" {
		t.Errorf("body = %+v, want the draft post", body)
	}
}

func assertInvalidID(t *testing.T, target string) {
	t.Helper()
	h, _ := newAdminHandler(t)

	rec := get(h, target)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerDetailAdmin_NonNumericIDIsBadRequest(t *testing.T) { assertInvalidID(t, "/abc") }

func TestHandlerDetailAdmin_ZeroIDIsBadRequest(t *testing.T) { assertInvalidID(t, "/0") }

func TestHandlerDetailAdmin_NegativeIDIsBadRequest(t *testing.T) { assertInvalidID(t, "/-1") }

func TestHandlerDetailAdmin_UnknownIDIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(4)).Return(db.Post{}, pgx.ErrNoRows)

	rec := get(h, "/4")

	if rec.Code != http.StatusNotFound || decodeError(t, rec).Error.Code != "not_found" {
		t.Errorf("status = %d body = %s, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestHandlerDetailAdmin_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(4)).Return(db.Post{}, errors.New("connection lost"))

	rec := get(h, "/4")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerCreate_MissingStatusDefaultsToDraft(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.CreatePostParams
	expectCreateEcho(querier, &sent)

	rec := sendPost(h, "/", `{"slug":"belajar-keigo","title":"Belajar Keigo"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body = %s, want 201", rec.Code, rec.Body.String())
	}
	if sent.Status != "draft" || sent.PublishedAt != nil {
		t.Errorf("status/published_at = %q/%v, want draft without published_at", sent.Status, sent.PublishedAt)
	}
}

func TestHandlerCreate_PublishedSetsPublishedAt(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.CreatePostParams
	expectCreateEcho(querier, &sent)

	rec := sendPost(h, "/", `{"slug":"belajar-keigo","title":"Belajar Keigo","status":"published"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	var body post.DetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.PublishedAt == nil {
		t.Error("published_at = nil, want a time for a published post")
	}
}

func TestHandlerCreate_SavesBodyExcerptAndCover(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.CreatePostParams
	expectCreateEcho(querier, &sent)

	rec := sendPost(h, "/", `{"slug":"a","title":"A","excerpt":"ringkas","cover_url":"https://x.test/a.jpg","body":"isi tulisan"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body = %s, want 201", rec.Code, rec.Body.String())
	}
	if sent.Body != "isi tulisan" || sent.Excerpt.String != "ringkas" || sent.CoverUrl.String != "https://x.test/a.jpg" {
		t.Errorf("params = %+v, want body, excerpt and cover_url saved", sent)
	}
}

func TestHandlerCreate_InvalidJSONIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendPost(h, "/", `{not json`)

	if rec.Code != http.StatusBadRequest || decodeError(t, rec).Error.Code != "invalid_json" {
		t.Errorf("status = %d body = %s, want 400 invalid_json", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_EmptyBodyIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendPost(h, "/", ``)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerCreate_UnknownFieldIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendPost(h, "/", `{"slug":"a","title":"A","foo":"bar"}`)

	if rec.Code != http.StatusBadRequest || decodeError(t, rec).Error.Code != "invalid_json" {
		t.Errorf("status = %d body = %s, want 400 invalid_json", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_InvalidFieldsAreUnprocessable(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := sendPost(h, "/", `{"slug":"Bad Slug","title":"","status":"archived"}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	body := decodeError(t, rec)
	var details map[string]string
	if err := json.Unmarshal(body.Error.Details, &details); err != nil {
		t.Fatalf("decode details: %v", err)
	}
	for _, field := range []string{"slug", "title", "status"} {
		if details[field] == "" {
			t.Errorf("details = %v, want an error for %s", details, field)
		}
	}
	if body.Error.Code != "validation_failed" {
		t.Errorf("code = %q, want validation_failed", body.Error.Code)
	}
}

func TestHandlerCreate_SlugTakenIsConflict(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().CreatePost(gomock.Any(), gomock.Any()).Return(db.Post{}, &pgconn.PgError{Code: "23505"})

	rec := sendPost(h, "/", `{"slug":"belajar-keigo","title":"Belajar Keigo"}`)

	if rec.Code != http.StatusConflict || decodeError(t, rec).Error.Code != "slug_taken" {
		t.Errorf("status = %d body = %s, want 409 slug_taken", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().CreatePost(gomock.Any(), gomock.Any()).Return(db.Post{}, errors.New("connection lost"))

	rec := sendPost(h, "/", `{"slug":"belajar-keigo","title":"Belajar Keigo"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerCreate_PublicRouterHasNoPostRoute(t *testing.T) {
	h, _ := newHandler(t)

	rec := sendPost(h, "/", `{"slug":"a","title":"A"}`)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestHandlerListAdmin_SendsStatusToTheQuery(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.ListAdminPostsParams
	querier.EXPECT().ListAdminPosts(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListAdminPostsParams) ([]db.ListAdminPostsRow, error) {
			sent = p
			return nil, nil
		})

	rec := get(h, "/?status=draft")

	if rec.Code != http.StatusOK || sent.Status != (pgtype.Text{String: "draft", Valid: true}) {
		t.Errorf("status = %d params = %+v, want 200 and status draft", rec.Code, sent)
	}
}

func TestHandlerListAdmin_UnknownStatusIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := get(h, "/?status=deleted")

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"status"`) {
		t.Errorf("status = %d body = %s, want 400 with a status detail", rec.Code, rec.Body.String())
	}
}

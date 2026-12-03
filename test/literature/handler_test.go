package literature_test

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
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/literature"
	"github.com/nerinejaponica/api/test/mock"
)

// newHandler BUILDS THE LITERATURE ROUTER ON TOP OF A MOCKED DATABASE
func newHandler(t *testing.T) (http.Handler, *mock.MockQuerier) {
	t.Helper()
	svc, querier := newService(t)
	return literature.NewHandler(svc).Routes(), querier
}

// newAdminHandler BUILDS THE ADMIN LITERATURE ROUTER ON TOP OF A MOCKED DATABASE
func newAdminHandler(t *testing.T) (http.Handler, *mock.MockQuerier) {
	t.Helper()
	svc, querier := newService(t)
	return literature.NewHandler(svc).AdminRoutes(), querier
}

// post SENDS ONE POST REQUEST WITH A JSON BODY AND RETURNS THE RECORDED RESPONSE
func post(h http.Handler, target, body string) *httptest.ResponseRecorder {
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

// get SENDS ONE GET REQUEST AND RETURNS THE RECORDED RESPONSE
func get(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestHandlerList_ReturnsPublishedLiteratureWithNextCursor(t *testing.T) {
	h, querier := newHandler(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListPublishedLiterature(gomock.Any(), gomock.Any()).Return([]db.ListPublishedLiteratureRow{
		{ID: 2, Slug: "b", Status: "published", PublishedAt: &at},
		{ID: 1, Slug: "a", Status: "published", PublishedAt: &at},
	}, nil)

	rec := get(h, "/?limit=1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body httpx.ListResponse[literature.Response]
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].Slug != "b" {
		t.Errorf("data = %+v, want only literature b", body.Data)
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
	querier.EXPECT().ListPublishedLiterature(gomock.Any(), gomock.Any()).Return(nil, errors.New("connection lost"))

	rec := get(h, "/")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerDetail_ReturnsLiterature(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "ningen-shikkaku").Return(db.Literature{
		ID: 1, Slug: "ningen-shikkaku", TitleJa: "人間失格", Status: "published",
		Body: "恥の多い生涯を送って来ました。", Footnotes: json.RawMessage(`[]`),
	}, nil)

	rec := get(h, "/ningen-shikkaku")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body literature.DetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Slug != "ningen-shikkaku" || body.TitleJA != "人間失格" || body.Body != "恥の多い生涯を送って来ました。" {
		t.Errorf("body = %+v, want literature ningen-shikkaku with its body", body)
	}
}

func TestHandlerDetail_UnknownSlugIsNotFound(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "missing").Return(db.Literature{}, pgx.ErrNoRows)

	rec := get(h, "/missing")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandlerDetail_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "ningen-shikkaku").Return(db.Literature{}, errors.New("connection lost"))

	rec := get(h, "/ningen-shikkaku")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerRoutes_OnlyGetIsAllowed(t *testing.T) {
	h, _ := newHandler(t)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestHandlerListAdmin_ReturnsDraftAndPublishedWithNextCursor(t *testing.T) {
	h, querier := newAdminHandler(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListAdminLiterature(gomock.Any(), gomock.Any()).Return([]db.ListAdminLiteratureRow{
		{ID: 2, Slug: "draft", Status: "draft"},
		{ID: 1, Slug: "live", Status: "published", PublishedAt: &at},
	}, nil)

	rec := get(h, "/?limit=1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body httpx.ListResponse[literature.Response]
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
	querier.EXPECT().ListAdminLiterature(gomock.Any(), gomock.Any()).Return(nil, errors.New("connection lost"))

	rec := get(h, "/")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerDetailAdmin_ReturnsDraft(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{
		ID: 4, Slug: "draft", TitleJa: "下書き", Status: "draft", Footnotes: json.RawMessage(`[]`),
	}, nil)

	rec := get(h, "/4")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body literature.DetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != 4 || body.Status != "draft" {
		t.Errorf("body = %+v, want the draft literature", body)
	}
}

// assertInvalidID CHECKS THAT THE ADMIN DETAIL ROUTE REJECTS THE ID BEFORE TOUCHING THE DATABASE
func assertInvalidID(t *testing.T, target string) {
	t.Helper()
	h, _ := newAdminHandler(t)

	rec := get(h, target)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if !strings.Contains(string(decodeError(t, rec).Error.Details), `"id"`) {
		t.Errorf("body = %s, want an error for id", rec.Body.String())
	}
}

func TestHandlerDetailAdmin_NonNumericIDIsBadRequest(t *testing.T) { assertInvalidID(t, "/abc") }

func TestHandlerDetailAdmin_ZeroIDIsBadRequest(t *testing.T) { assertInvalidID(t, "/0") }

func TestHandlerDetailAdmin_NegativeIDIsBadRequest(t *testing.T) { assertInvalidID(t, "/-1") }

func TestHandlerDetailAdmin_UnknownIDIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(999)).Return(db.Literature{}, pgx.ErrNoRows)

	rec := get(h, "/999")

	if rec.Code != http.StatusNotFound || decodeError(t, rec).Error.Code != "not_found" {
		t.Errorf("status = %d body = %s, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestHandlerDetailAdmin_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{}, errors.New("connection lost"))

	rec := get(h, "/4")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerCreate_MissingStatusDefaultsToDraft(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)

	rec := post(h, "/", `{"slug":"ningen-shikkaku","title_ja":"人間失格"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body = %s, want 201", rec.Code, rec.Body.String())
	}
	if sent.Status != "draft" || sent.PublishedAt != nil {
		t.Errorf("status/published_at = %q/%v, want draft without published_at", sent.Status, sent.PublishedAt)
	}
}

func TestHandlerCreate_PublishedSetsPublishedAt(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)

	rec := post(h, "/", `{"slug":"ningen-shikkaku","title_ja":"人間失格","status":"published"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	var body literature.DetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.PublishedAt == nil {
		t.Error("published_at = nil, want a time for a published literature")
	}
}

func TestHandlerCreate_SavesBodyAndFootnotes(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)

	rec := post(h, "/", `{"slug":"a","title_ja":"A","body":"本文[^1]","footnotes":[{"id":1,"text":"catatan"}]}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body = %s, want 201", rec.Code, rec.Body.String())
	}
	if sent.Body != "本文[^1]" || string(sent.Footnotes) != `[{"id":1,"text":"catatan"}]` {
		t.Errorf("body/footnotes = %q/%s, want them saved", sent.Body, sent.Footnotes)
	}
}

func TestHandlerCreate_InvalidJSONIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", `{not json`)

	if rec.Code != http.StatusBadRequest || decodeError(t, rec).Error.Code != "invalid_json" {
		t.Errorf("status = %d body = %s, want 400 invalid_json", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_EmptyBodyIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", ``)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerCreate_UnknownFieldIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", `{"slug":"a","title_ja":"A","foo":"bar"}`)

	if rec.Code != http.StatusBadRequest || decodeError(t, rec).Error.Code != "invalid_json" {
		t.Errorf("status = %d body = %s, want 400 invalid_json", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_InvalidFieldsAreUnprocessable(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", `{"slug":"Bad Slug","title_ja":"","status":"archived","footnotes":[{"id":0,"text":""}]}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	body := decodeError(t, rec)
	var details map[string]string
	if err := json.Unmarshal(body.Error.Details, &details); err != nil {
		t.Fatalf("decode details: %v", err)
	}
	for _, field := range []string{"slug", "title_ja", "status", "footnotes[0].id", "footnotes[0].text"} {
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
	querier.EXPECT().CreateLiterature(gomock.Any(), gomock.Any()).Return(db.Literature{}, &pgconn.PgError{Code: "23505"})

	rec := post(h, "/", `{"slug":"ningen-shikkaku","title_ja":"人間失格"}`)

	if rec.Code != http.StatusConflict || decodeError(t, rec).Error.Code != "slug_taken" {
		t.Errorf("status = %d body = %s, want 409 slug_taken", rec.Code, rec.Body.String())
	}
}

func TestHandlerCreate_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().CreateLiterature(gomock.Any(), gomock.Any()).Return(db.Literature{}, errors.New("connection lost"))

	rec := post(h, "/", `{"slug":"ningen-shikkaku","title_ja":"人間失格"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerCreate_PublicRouterHasNoPostRoute(t *testing.T) {
	h, _ := newHandler(t)

	rec := post(h, "/", `{"slug":"a","title_ja":"A"}`)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

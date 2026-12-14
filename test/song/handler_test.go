package song_test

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
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/lyrics"
	"github.com/nerinejaponica/api/internal/song"
	"github.com/nerinejaponica/api/test/mock"
)

// newHandler BUILDS THE SONG ROUTER ON TOP OF A MOCKED DATABASE
func newHandler(t *testing.T) (http.Handler, *mock.MockQuerier) {
	t.Helper()
	svc, querier := newService(t)
	return song.NewHandler(svc, "").Routes(), querier
}

// newAdminHandler BUILDS THE ADMIN SONG ROUTER ON TOP OF A MOCKED DATABASE
func newAdminHandler(t *testing.T) (http.Handler, *mock.MockQuerier) {
	t.Helper()
	svc, querier := newService(t)
	return song.NewHandler(svc, "").AdminRoutes(), querier
}

// post SENDS ONE POST REQUEST WITH A JSON BODY AND RETURNS THE RECORDED RESPONSE
func post(h http.Handler, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, target, strings.NewReader(body)))
	return rec
}

// put SENDS ONE PUT REQUEST WITH A JSON BODY AND RETURNS THE RECORDED RESPONSE
func put(h http.Handler, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, target, strings.NewReader(body)))
	return rec
}

// expectCurrentSong MAKES THE MOCKED DATABASE RETURN THE SONG THAT IS ABOUT TO BE UPDATED
func expectCurrentSong(querier *mock.MockQuerier, current db.Song) {
	querier.EXPECT().GetSongByID(gomock.Any(), current.ID).Return(current, nil)
}

// expectUpdateEchoSong MAKES THE MOCKED DATABASE SAVE EXACTLY WHAT IT RECEIVES AND REPORTS THE PARAMS
func expectUpdateEchoSong(querier *mock.MockQuerier, sent *db.UpdateSongParams) {
	querier.EXPECT().UpdateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.UpdateSongParams) (db.Song, error) {
			*sent = arg
			return db.Song{
				ID: arg.ID, Slug: arg.Slug, TitleJa: arg.TitleJa, Status: arg.Status,
				PublishedAt: arg.PublishedAt, MediaLinks: arg.MediaLinks,
			}, nil
		})
}

// assertInvalidUpdateID CHECKS THAT THE UPDATE ROUTE REJECTS THE ID BEFORE TOUCHING THE DATABASE
func assertInvalidUpdateID(t *testing.T, target string) {
	t.Helper()
	h, _ := newAdminHandler(t)

	rec := put(h, target, `{"slug":"izayoi","title_ja":"十六夜","status":"draft"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	var body struct {
		Error struct {
			Details map[string]string `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Details["id"] == "" {
		t.Errorf("details = %v, want an error for id", body.Error.Details)
	}
}

// expectCreateEcho MAKES THE MOCKED DATABASE SAVE EXACTLY WHAT IT RECEIVES AND REPORTS THE PARAMS
func expectCreateEcho(querier *mock.MockQuerier, sent *db.CreateSongParams) {
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.CreateSongParams) (db.Song, error) {
			*sent = arg
			return db.Song{
				ID: 1, Slug: arg.Slug, TitleJa: arg.TitleJa, Status: arg.Status, Album: arg.Album,
				MediaLinks: arg.MediaLinks, Lyrics: arg.Lyrics, Footnotes: arg.Footnotes,
			}, nil
		})
}

// errorDetails DECODES THE details OBJECT OF AN ERROR RESPONSE
func errorDetails(t *testing.T, rec *httptest.ResponseRecorder) map[string]json.RawMessage {
	t.Helper()
	var body struct {
		Error struct {
			Code    string                     `json:"code"`
			Details map[string]json.RawMessage `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body.Error.Details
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
	expectNoRelations(querier)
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

// assertInvalidID CHECKS THAT THE ADMIN DETAIL ROUTE REJECTS THE ID BEFORE TOUCHING THE DATABASE
func assertInvalidID(t *testing.T, target string) {
	t.Helper()
	h, _ := newAdminHandler(t)

	rec := get(h, target)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	var body struct {
		Error struct {
			Details map[string]string `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Details["id"] == "" {
		t.Errorf("details = %v, want an error for id", body.Error.Details)
	}
}

func TestHandlerListAdmin_ReturnsDraftAndPublishedWithNextCursor(t *testing.T) {
	h, querier := newAdminHandler(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListAdminSongs(gomock.Any(), gomock.Any()).Return([]db.ListAdminSongsRow{
		{ID: 3, Slug: "draft-song", Status: "draft"},
		{ID: 2, Slug: "b", Status: "published", PublishedAt: &at},
		{ID: 1, Slug: "a", Status: "published", PublishedAt: &at},
	}, nil)

	rec := get(h, "/?limit=2")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body httpx.ListResponse[song.Response]
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body.Data) != 2 || body.Data[0].Status != "draft" || body.Data[1].Status != "published" {
		t.Errorf("data = %+v, want a draft then a published song", body.Data)
	}
	if body.NextCursor == nil {
		t.Error("next_cursor = nil, want a cursor because another page exists")
	}
}

func TestHandlerListAdmin_InvalidQueryIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := get(h, "/?limit=0&cursor=garbage")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	var body struct {
		Error struct {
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

func TestHandlerListAdmin_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ListAdminSongs(gomock.Any(), gomock.Any()).Return(nil, errors.New("connection lost"))

	rec := get(h, "/")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerDetailAdmin_ReturnsDraftSong(t *testing.T) {
	h, querier := newAdminHandler(t)
	expectNoRelations(querier)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{
		ID: 5, Slug: "draft-song", TitleJa: "下書き", Status: "draft",
		Lyrics: json.RawMessage(`{"schemaVersion":1,"stanzas":[]}`),
	}, nil)

	rec := get(h, "/5")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body song.DetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != 5 || body.Status != "draft" || body.PublishedAt != nil {
		t.Errorf("body = %+v, want draft song 5 without published_at", body)
	}
}

func TestHandlerDetailAdmin_NonNumericIDIsBadRequest(t *testing.T) {
	assertInvalidID(t, "/abc")
}

func TestHandlerDetailAdmin_ZeroIDIsBadRequest(t *testing.T) {
	assertInvalidID(t, "/0")
}

func TestHandlerDetailAdmin_NegativeIDIsBadRequest(t *testing.T) {
	assertInvalidID(t, "/-1")
}

func TestHandlerDetailAdmin_UnknownIDIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(999)).Return(db.Song{}, pgx.ErrNoRows)

	rec := get(h, "/999")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandlerDetailAdmin_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{}, errors.New("connection lost"))

	rec := get(h, "/5")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerCreate_ReturnsCreatedSongWithoutLyrics(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.CreateSongParams
	expectCreateEcho(querier, &sent)

	rec := post(h, "/", `{"slug":"izayoi","title_ja":"十六夜"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	var body song.MetadataResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Slug != "izayoi" || body.Status != "draft" {
		t.Errorf("body = %+v, want a draft izayoi", body)
	}
	for _, field := range []string{"lyrics", "footnotes", "warnings"} {
		if strings.Contains(rec.Body.String(), `"`+field+`"`) {
			t.Errorf("body = %s, want no %q because lyrics are not part of this endpoint", rec.Body.String(), field)
		}
	}
}

func TestHandlerCreate_NormalizesBeforeSaving(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.CreateSongParams
	expectCreateEcho(querier, &sent)

	rec := post(h, "/", `{"slug":" izayoi ","title_ja":" 十六夜 ","album":"  Album  ","composer":"   "}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if sent.Slug != "izayoi" || sent.TitleJa != "十六夜" || sent.Status != "draft" {
		t.Errorf("sent = %+v, want trimmed slug and title with draft status", sent)
	}
	if sent.Album.String != "Album" || sent.Composer.Valid {
		t.Errorf("album/composer = %+v/%+v, want Album and NULL", sent.Album, sent.Composer)
	}
}

func TestHandlerCreate_InvalidFieldsAreUnprocessable(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", `{"slug":"Bad Slug","title_ja":"","year":1800}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	details := errorDetails(t, rec)
	for _, field := range []string{"slug", "title_ja", "year"} {
		if _, ok := details[field]; !ok {
			t.Errorf("details = %v, want an error for %q", details, field)
		}
	}
}

func TestHandlerCreate_LyricsInBodyAreRejected(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", `{"slug":"izayoi","title_ja":"十六夜","lyrics":{"schemaVersion":1,"stanzas":[]}}`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 because lyrics are sent to their own endpoint", rec.Code)
	}
}

func TestHandlerCreate_MalformedJSONIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", `{"slug":`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerCreate_UnknownFieldIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", `{"slug":"izayoi","title_ja":"十六夜","artist":"x"}`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerCreate_EmptyBodyIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := post(h, "/", ``)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerCreate_TakenSlugIsConflict(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).Return(db.Song{}, &pgconn.PgError{Code: "23505"})

	rec := post(h, "/", `{"slug":"izayoi","title_ja":"十六夜"}`)

	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rec.Code)
	}
}

func TestHandlerCreate_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).Return(db.Song{}, errors.New("connection lost"))

	rec := post(h, "/", `{"slug":"izayoi","title_ja":"十六夜"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerCreate_PublicRouterHasNoPostRoute(t *testing.T) {
	h, _ := newHandler(t)

	rec := post(h, "/", `{"slug":"izayoi","title_ja":"十六夜"}`)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405 because creating is an admin action", rec.Code)
	}
}

func TestHandlerUpdate_ReturnsUpdatedSongWithoutLyrics(t *testing.T) {
	h, querier := newAdminHandler(t)
	expectCurrentSong(querier, db.Song{ID: 5, Slug: "izayoi", Status: "draft"})
	var sent db.UpdateSongParams
	expectUpdateEchoSong(querier, &sent)

	rec := put(h, "/5", `{"slug":"izayoi","title_ja":"月明かり","status":"draft"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if string(body["title_ja"]) != `"月明かり"` || string(body["status"]) != `"draft"` {
		t.Errorf("body = %s, want the updated draft song", rec.Body.String())
	}
	for _, field := range []string{"lyrics", "footnotes", "warnings"} {
		if _, found := body[field]; found {
			t.Errorf("body = %s, want no %q because lyrics are not part of this endpoint", rec.Body.String(), field)
		}
	}
}

func TestHandlerUpdate_NormalizesBeforeSaving(t *testing.T) {
	h, querier := newAdminHandler(t)
	expectCurrentSong(querier, db.Song{ID: 5, Slug: "izayoi", Status: "draft"})
	var sent db.UpdateSongParams
	expectUpdateEchoSong(querier, &sent)

	rec := put(h, "/5", `{"slug":" izayoi ","title_ja":" 十六夜 ","status":" published ","album":"  Album  ","composer":"   "}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if sent.Slug != "izayoi" || sent.TitleJa != "十六夜" || sent.Status != "published" {
		t.Errorf("sent = %+v, want trimmed slug, title and status", sent)
	}
	if sent.Album.String != "Album" || sent.Composer.Valid {
		t.Errorf("album/composer = %+v/%+v, want Album and NULL", sent.Album, sent.Composer)
	}
}

func TestHandlerUpdate_LyricsInBodyAreRejected(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := put(h, "/5", `{"slug":"izayoi","title_ja":"十六夜","status":"draft","lyrics":{"schemaVersion":1,"stanzas":[]},"footnotes":[]}`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 because lyrics are sent to their own endpoint", rec.Code)
	}
}

func TestHandlerUpdate_MissingStatusIsUnprocessable(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := put(h, "/5", `{"slug":"izayoi","title_ja":"十六夜"}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422 so that an update never unpublishes by accident", rec.Code)
	}
	if _, found := errorDetails(t, rec)["status"]; !found {
		t.Errorf("details = %v, want an error for status", errorDetails(t, rec))
	}
}

func TestHandlerUpdate_InvalidFieldsAreUnprocessable(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := put(h, "/5", `{"slug":"Bad Slug","title_ja":"","status":"archived","year":1800}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	details := errorDetails(t, rec)
	for _, field := range []string{"slug", "title_ja", "status", "year"} {
		if _, found := details[field]; !found {
			t.Errorf("details = %v, want an error for %q", details, field)
		}
	}
}

func TestHandlerUpdate_NonNumericIDIsBadRequest(t *testing.T) {
	assertInvalidUpdateID(t, "/abc")
}

func TestHandlerUpdate_ZeroIDIsBadRequest(t *testing.T) {
	assertInvalidUpdateID(t, "/0")
}

func TestHandlerUpdate_NegativeIDIsBadRequest(t *testing.T) {
	assertInvalidUpdateID(t, "/-1")
}

func TestHandlerUpdate_MalformedJSONIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := put(h, "/5", `{"slug":`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerUpdate_UnknownFieldIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := put(h, "/5", `{"id":5,"slug":"izayoi","title_ja":"十六夜","status":"draft"}`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 because id belongs in the path", rec.Code)
	}
}

func TestHandlerUpdate_EmptyBodyIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := put(h, "/5", ``)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerUpdate_UnknownIDIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(999)).Return(db.Song{}, pgx.ErrNoRows)

	rec := put(h, "/999", `{"slug":"izayoi","title_ja":"十六夜","status":"draft"}`)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandlerUpdate_ChangingSlugAfterPublishIsConflictWithSlugLockedCode(t *testing.T) {
	h, querier := newAdminHandler(t)
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	expectCurrentSong(querier, db.Song{ID: 5, Slug: "old-slug", Status: "published", PublishedAt: &first})

	rec := put(h, "/5", `{"slug":"izayoi","title_ja":"十六夜","status":"published"}`)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != "slug_locked" {
		t.Errorf("code = %q, want slug_locked", body.Error.Code)
	}
}

func TestHandlerUpdate_TakenSlugIsConflictWithSlugTakenCode(t *testing.T) {
	h, querier := newAdminHandler(t)
	expectCurrentSong(querier, db.Song{ID: 5, Slug: "old-slug", Status: "draft"})
	querier.EXPECT().UpdateSong(gomock.Any(), gomock.Any()).Return(db.Song{}, &pgconn.PgError{Code: "23505"})

	rec := put(h, "/5", `{"slug":"izayoi","title_ja":"十六夜","status":"draft"}`)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != "slug_taken" {
		t.Errorf("code = %q, want slug_taken", body.Error.Code)
	}
}

func TestHandlerUpdate_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{}, errors.New("connection lost"))

	rec := put(h, "/5", `{"slug":"izayoi","title_ja":"十六夜","status":"draft"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerUpdate_PublicRouterHasNoPutRoute(t *testing.T) {
	h, _ := newHandler(t)

	rec := put(h, "/izayoi", `{"slug":"izayoi","title_ja":"十六夜","status":"draft"}`)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405 because updating is an admin action", rec.Code)
	}
}

// expectUpdateLyricsEcho MAKES THE MOCKED DATABASE SAVE EXACTLY WHAT IT RECEIVES AND REPORTS THE PARAMS
func expectUpdateLyricsEcho(querier *mock.MockQuerier, sent *db.UpdateSongLyricsParams) {
	querier.EXPECT().UpdateSongLyrics(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.UpdateSongLyricsParams) (db.Song, error) {
			*sent = arg
			return db.Song{ID: arg.ID, Lyrics: arg.Lyrics, Footnotes: arg.Footnotes}, nil
		})
}

func TestHandlerUpdateLyrics_ReturnsSavedLyricsWithEmptyWarnings(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.UpdateSongLyricsParams
	expectUpdateLyricsEcho(querier, &sent)

	rec := put(h, "/5/lyrics", `{"lyrics":{"schemaVersion":1,"stanzas":[{"lines":[{"ja":"あ","romaji":"a"}],"translations":[{"span":1,"text":"uji"}]}]}}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body song.LyricsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != 5 || sent.ID != 5 || body.Warnings == nil || len(body.Warnings) != 0 {
		t.Errorf("body = %+v, sent id = %d, want song 5 and an empty warnings list", body, sent.ID)
	}
	if !strings.Contains(string(body.Lyrics), `"romaji":"a"`) {
		t.Errorf("lyrics = %s, want the saved lyrics", body.Lyrics)
	}
}

func TestHandlerUpdateLyrics_ResponseHasNoSongInformation(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.UpdateSongLyricsParams
	expectUpdateLyricsEcho(querier, &sent)

	rec := put(h, "/5/lyrics", `{}`)

	for _, field := range []string{"slug", "title_ja", "status", "published_at"} {
		if strings.Contains(rec.Body.String(), `"`+field+`"`) {
			t.Errorf("body = %s, want no %q because song information is not part of this endpoint", rec.Body.String(), field)
		}
	}
}

func TestHandlerUpdateLyrics_EmptyBodyObjectClearsLyrics(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.UpdateSongLyricsParams
	expectUpdateLyricsEcho(querier, &sent)

	rec := put(h, "/5/lyrics", `{}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if string(sent.Lyrics) != `{"schemaVersion":1,"stanzas":[]}` || string(sent.Footnotes) != `[]` {
		t.Errorf("lyrics/footnotes = %s/%s, want an empty document and an empty list", sent.Lyrics, sent.Footnotes)
	}
}

func TestHandlerUpdateLyrics_UnusedFootnoteIsReturnedAsWarning(t *testing.T) {
	h, querier := newAdminHandler(t)
	var sent db.UpdateSongLyricsParams
	expectUpdateLyricsEcho(querier, &sent)

	rec := put(h, "/5/lyrics", `{"footnotes":[{"id":1,"text":"catatan"}]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 because a warning does not block saving", rec.Code)
	}
	var body song.LyricsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body.Warnings) != 1 || body.Warnings[0].Path != "footnotes[0]" {
		t.Errorf("warnings = %+v, want one warning at footnotes[0]", body.Warnings)
	}
}

func TestHandlerUpdateLyrics_InvalidLyricsAreUnprocessableWithPath(t *testing.T) {
	h, _ := newAdminHandler(t)
	body := `{"lyrics":{"schemaVersion":1,"stanzas":[{"lines":[{"ja":"あ","romaji":"a"}],"translations":[{"span":2,"text":"uji"}]}]}}`

	rec := put(h, "/5/lyrics", body)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	var issues []lyrics.Issue
	if err := json.Unmarshal(errorDetails(t, rec)["lyrics"], &issues); err != nil {
		t.Fatalf("decode lyrics details: %v", err)
	}
	if len(issues) != 1 || issues[0].Path != "stanzas[0].translations" {
		t.Errorf("issues = %+v, want one issue at stanzas[0].translations", issues)
	}
}

func TestHandlerUpdateLyrics_SongInformationInBodyIsRejected(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := put(h, "/5/lyrics", `{"slug":"izayoi","lyrics":{"schemaVersion":1,"stanzas":[]}}`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 because song information has its own endpoint", rec.Code)
	}
}

func TestHandlerUpdateLyrics_MalformedJSONIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := put(h, "/5/lyrics", `{"lyrics":`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerUpdateLyrics_InvalidIDIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	for _, id := range []string{"abc", "0", "-1"} {
		rec := put(h, "/"+id+"/lyrics", `{}`)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("id %q: status = %d, want 400", id, rec.Code)
		}
	}
}

func TestHandlerUpdateLyrics_UnknownSongIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().UpdateSongLyrics(gomock.Any(), gomock.Any()).Return(db.Song{}, pgx.ErrNoRows)

	rec := put(h, "/5/lyrics", `{}`)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandlerUpdateLyrics_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().UpdateSongLyrics(gomock.Any(), gomock.Any()).Return(db.Song{}, errors.New("connection lost"))

	rec := put(h, "/5/lyrics", `{}`)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

// del SENDS ONE DELETE REQUEST AND RETURNS THE RECORDED RESPONSE
func del(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, target, nil))
	return rec
}

func TestHandlerDelete_DeletedSongIsNoContent(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().DeleteDraftSong(gomock.Any(), int64(5)).Return(int64(1), nil)

	rec := del(h, "/5")

	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}
}

func TestHandlerDelete_UnknownSongIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().DeleteDraftSong(gomock.Any(), int64(5)).Return(int64(0), nil)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{}, pgx.ErrNoRows)

	rec := del(h, "/5")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandlerDelete_PublishedSongIsConflict(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().DeleteDraftSong(gomock.Any(), int64(5)).Return(int64(0), nil)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{ID: 5, Status: "published"}, nil)

	rec := del(h, "/5")

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != "song_published" {
		t.Errorf("code = %q, want song_published", body.Error.Code)
	}
}

func TestHandlerDelete_InvalidIDIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	for _, id := range []string{"abc", "0", "-1"} {
		rec := del(h, "/"+id)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("id %q: status = %d, want 400", id, rec.Code)
		}
	}
}

func TestHandlerDelete_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().DeleteDraftSong(gomock.Any(), gomock.Any()).Return(int64(0), errors.New("connection lost"))

	rec := del(h, "/5")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

package literature_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/literature"
	"github.com/nerinejaponica/api/test/mock"
)

// newService BUILDS A SERVICE ON TOP OF A MOCKED DATABASE
func expectNoTags(querier *mock.MockQuerier) {
	querier.EXPECT().ListLiteratureTags(gomock.Any(), gomock.Any()).Return(nil, nil)
}

func newService(t *testing.T) (*literature.Service, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return literature.NewService(querier), querier
}

func TestListPublished_MapsRowsToResponses(t *testing.T) {
	svc, querier := newService(t)
	publishedAt := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListPublishedLiterature(gomock.Any(), gomock.Any()).Return([]db.ListPublishedLiteratureRow{
		{
			ID: 1, Slug: "ningen-shikkaku", TitleJa: "人間失格", Status: "published", PublishedAt: &publishedAt,
			OriginalAuthor: pgtype.Text{String: "太宰治", Valid: true},
			Year:           pgtype.Int2{Int16: 1948, Valid: true},
		},
	}, nil)

	got, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 20})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 1 || got.Data[0].Slug != "ningen-shikkaku" || got.Data[0].TitleJA != "人間失格" {
		t.Fatalf("got %+v, want one literature ningen-shikkaku", got.Data)
	}
	if got.Data[0].OriginalAuthor == nil || *got.Data[0].OriginalAuthor != "太宰治" {
		t.Errorf("original_author = %v, want 太宰治", got.Data[0].OriginalAuthor)
	}
	if got.Data[0].Year == nil || *got.Data[0].Year != 1948 {
		t.Errorf("year = %v, want 1948", got.Data[0].Year)
	}
	if got.Data[0].TitleID != nil || got.Data[0].CoverURL != nil {
		t.Errorf("title_id/cover = %v/%v, want nil for NULL columns", got.Data[0].TitleID, got.Data[0].CoverURL)
	}
	if got.NextCursor != nil {
		t.Errorf("next_cursor = %v, want nil on the last page", *got.NextCursor)
	}
}

func TestListPublished_FirstPageSendsNoCursorAndFetchesOneExtraRow(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ListPublishedLiteratureParams
	querier.EXPECT().ListPublishedLiterature(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListPublishedLiteratureParams) ([]db.ListPublishedLiteratureRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListPublished(context.Background(), httpx.Page{Limit: 5})

	if sent.PageSize != 6 {
		t.Errorf("page size = %d, want 6 (limit + 1)", sent.PageSize)
	}
	if sent.CursorPublishedAt != nil || sent.CursorID.Valid {
		t.Errorf("cursor = %v/%v, want none on first page", sent.CursorPublishedAt, sent.CursorID)
	}
}

func TestListPublished_PassesCursorToQuery(t *testing.T) {
	svc, querier := newService(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	var sent db.ListPublishedLiteratureParams
	querier.EXPECT().ListPublishedLiterature(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListPublishedLiteratureParams) ([]db.ListPublishedLiteratureRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListPublished(context.Background(), httpx.Page{Limit: 5, Cursor: &httpx.Cursor{PublishedAt: &at, ID: 7}})

	if sent.CursorPublishedAt == nil || !sent.CursorPublishedAt.Equal(at) {
		t.Errorf("cursor published_at = %v, want %v", sent.CursorPublishedAt, at)
	}
	if !sent.CursorID.Valid || sent.CursorID.Int64 != 7 {
		t.Errorf("cursor id = %+v, want 7", sent.CursorID)
	}
}

func TestListPublished_ExtraRowIsCutAndGivesNextCursor(t *testing.T) {
	svc, querier := newService(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListPublishedLiterature(gomock.Any(), gomock.Any()).Return([]db.ListPublishedLiteratureRow{
		{ID: 3, Slug: "c", PublishedAt: &at},
		{ID: 2, Slug: "b", PublishedAt: &at},
		{ID: 1, Slug: "a", PublishedAt: &at},
	}, nil)

	got, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 2})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 2 || got.Data[1].ID != 2 {
		t.Fatalf("data = %+v, want ids 3 and 2", got.Data)
	}
	if got.NextCursor == nil {
		t.Fatal("next_cursor = nil, want a cursor")
	}
	cursor, err := httpx.DecodeCursor(*got.NextCursor)
	if err != nil || cursor.ID != 2 || cursor.PublishedAt == nil || !cursor.PublishedAt.Equal(at) {
		t.Errorf("cursor = %+v, err %v, want id 2 and its published_at (last kept row)", cursor, err)
	}
}

func TestListPublished_NoRowsReturnsEmptyListNotNil(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListPublishedLiterature(gomock.Any(), gomock.Any()).Return(nil, nil)

	got, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 20})

	if err != nil || got.Data == nil || len(got.Data) != 0 {
		t.Errorf("got %#v, err %v, want empty non-nil list", got.Data, err)
	}
}

func TestListPublished_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().ListPublishedLiterature(gomock.Any(), gomock.Any()).Return(nil, dbErr)

	_, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 20})

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap %v", err, dbErr)
	}
}

func TestGetPublishedBySlug_MapsNullableColumns(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "ningen-shikkaku").Return(db.Literature{
		ID: 1, Slug: "ningen-shikkaku", TitleJa: "人間失格", Status: "published",
		Body:           "恥の多い生涯を送って来ました。",
		Footnotes:      json.RawMessage(`[]`),
		OriginalAuthor: pgtype.Text{String: "太宰治", Valid: true},
		AozoraUrl:      pgtype.Text{String: "https://www.aozora.gr.jp/cards/000035/card301.html", Valid: true},
		Year:           pgtype.Int2{Int16: 1948, Valid: true},
	}, nil)

	got, err := svc.GetPublishedBySlug(context.Background(), "ningen-shikkaku")

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.OriginalAuthor == nil || *got.OriginalAuthor != "太宰治" {
		t.Errorf("original_author = %v, want 太宰治", got.OriginalAuthor)
	}
	if got.AozoraURL == nil || *got.AozoraURL != "https://www.aozora.gr.jp/cards/000035/card301.html" {
		t.Errorf("aozora_url = %v, want the Aozora link", got.AozoraURL)
	}
	if got.Year == nil || *got.Year != 1948 {
		t.Errorf("year = %v, want 1948", got.Year)
	}
	if got.TitleID != nil || got.CoverURL != nil {
		t.Errorf("title_id/cover = %v/%v, want nil for NULL columns", got.TitleID, got.CoverURL)
	}
	if got.Body != "恥の多い生涯を送って来ました。" {
		t.Errorf("body = %q, want it passed through", got.Body)
	}
	if string(got.Footnotes) != `[]` {
		t.Errorf("footnotes = %s, want it passed through", got.Footnotes)
	}
}

func TestGetPublishedBySlug_NoRowsIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "missing").Return(db.Literature{}, pgx.ErrNoRows)

	_, err := svc.GetPublishedBySlug(context.Background(), "missing")

	if !errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetPublishedBySlug_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetPublishedLiteratureBySlug(gomock.Any(), "ningen-shikkaku").Return(db.Literature{}, dbErr)

	_, err := svc.GetPublishedBySlug(context.Background(), "ningen-shikkaku")

	if !errors.Is(err, dbErr) || errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want a wrapped database error, not ErrNotFound", err)
	}
}

func TestListAdmin_MapsDraftAndPublishedRows(t *testing.T) {
	svc, querier := newService(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListAdminLiterature(gomock.Any(), gomock.Any()).Return([]db.ListAdminLiteratureRow{
		{ID: 2, Slug: "draft", TitleJa: "下書き", Status: "draft"},
		{ID: 1, Slug: "live", TitleJa: "公開", Status: "published", PublishedAt: &at},
	}, nil)

	got, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 20})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 2 || got.Data[0].Status != "draft" || got.Data[0].PublishedAt != nil || got.Data[1].Status != "published" {
		t.Errorf("data = %+v, want a draft then a published item", got.Data)
	}
}

func TestListAdmin_FirstPageSendsNoCursorAndFetchesOneExtraRow(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ListAdminLiteratureParams
	querier.EXPECT().ListAdminLiterature(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListAdminLiteratureParams) ([]db.ListAdminLiteratureRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListAdmin(context.Background(), httpx.Page{Limit: 5})

	if sent.PageSize != 6 || sent.CursorID.Valid {
		t.Errorf("params = %+v, want page size 6 and no cursor", sent)
	}
}

func TestListAdmin_PassesCursorIDToQuery(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ListAdminLiteratureParams
	querier.EXPECT().ListAdminLiterature(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListAdminLiteratureParams) ([]db.ListAdminLiteratureRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListAdmin(context.Background(), httpx.Page{Limit: 5, Cursor: &httpx.Cursor{ID: 7}})

	if !sent.CursorID.Valid || sent.CursorID.Int64 != 7 {
		t.Errorf("cursor id = %+v, want 7", sent.CursorID)
	}
}

func TestListAdmin_ExtraRowIsCutAndCursorHasIDOnly(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListAdminLiterature(gomock.Any(), gomock.Any()).Return([]db.ListAdminLiteratureRow{
		{ID: 3}, {ID: 2}, {ID: 1},
	}, nil)

	got, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 2})

	if err != nil || len(got.Data) != 2 || got.NextCursor == nil {
		t.Fatalf("got %+v, err %v, want 2 items and a cursor", got, err)
	}
	cursor, err := httpx.DecodeCursor(*got.NextCursor)
	if err != nil || cursor.ID != 2 || cursor.PublishedAt != nil {
		t.Errorf("cursor = %+v, err %v, want id 2 without published_at", cursor, err)
	}
}

func TestListAdmin_NoRowsReturnsEmptyListNotNil(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListAdminLiterature(gomock.Any(), gomock.Any()).Return(nil, nil)

	got, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 20})

	if err != nil || got.Data == nil || len(got.Data) != 0 {
		t.Errorf("got %#v, err %v, want empty non-nil list", got.Data, err)
	}
}

func TestListAdmin_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().ListAdminLiterature(gomock.Any(), gomock.Any()).Return(nil, dbErr)

	_, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 20})

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap %v", err, dbErr)
	}
}

func TestGetByID_ReturnsDraftToo(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{
		ID: 4, Slug: "draft", TitleJa: "下書き", Status: "draft", Body: "本文", Footnotes: json.RawMessage(`[]`),
	}, nil)

	got, err := svc.GetByID(context.Background(), 4)

	if err != nil || got.ID != 4 || got.Status != "draft" || got.Body != "本文" {
		t.Errorf("got %+v, err %v, want the draft literature", got, err)
	}
}

func TestGetByID_NoRowsIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(9)).Return(db.Literature{}, pgx.ErrNoRows)

	_, err := svc.GetByID(context.Background(), 9)

	if !errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetByID_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{}, dbErr)

	_, err := svc.GetByID(context.Background(), 4)

	if !errors.Is(err, dbErr) || errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want a wrapped database error, not ErrNotFound", err)
	}
}

// expectCreateEcho MAKES THE MOCKED DATABASE REPORT THE PARAMS IT RECEIVES AND RETURN A ROW
func expectCreateEcho(querier *mock.MockQuerier, sent *db.CreateLiteratureParams) {
	querier.EXPECT().CreateLiterature(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.CreateLiteratureParams) (db.Literature, error) {
			*sent = p
			return db.Literature{ID: 1, Slug: p.Slug, TitleJa: p.TitleJa, Body: p.Body, Footnotes: p.Footnotes, Status: p.Status, PublishedAt: p.PublishedAt}, nil
		})
}

func TestCreate_DraftHasNoPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)

	got, err := svc.Create(context.Background(), validRequest())

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.PublishedAt != nil || got.PublishedAt != nil {
		t.Errorf("published_at = %v/%v, want nil for a draft", sent.PublishedAt, got.PublishedAt)
	}
}

func TestCreate_PublishedSetsPublishedAtToNow(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)
	req := validRequest()
	req.Status = "published"
	before := time.Now().UTC()

	_, err := svc.Create(context.Background(), req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.PublishedAt == nil || sent.PublishedAt.Before(before) || sent.PublishedAt.After(time.Now().UTC()) {
		t.Errorf("published_at = %v, want about now", sent.PublishedAt)
	}
}

func TestCreate_UnsentOptionalColumnsAreNull(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)

	_, _ = svc.Create(context.Background(), validRequest())

	if sent.TitleID.Valid || sent.OriginalAuthor.Valid || sent.Year.Valid || sent.AozoraUrl.Valid || sent.CoverUrl.Valid {
		t.Errorf("params = %+v, want NULL for every optional column", sent)
	}
}

func TestCreate_SentColumnsArePassedToQuery(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)
	req := validRequest()
	req.OriginalAuthor = strPtr("太宰治")
	req.Year = int16Ptr(1948)
	req.Body = "本文"

	_, _ = svc.Create(context.Background(), req)

	if !sent.OriginalAuthor.Valid || sent.OriginalAuthor.String != "太宰治" || !sent.Year.Valid || sent.Year.Int16 != 1948 || sent.Body != "本文" {
		t.Errorf("params = %+v, want author, year and body passed through", sent)
	}
}

func TestCreate_FootnotesAreStoredAsJSONList(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)
	req := validRequest()
	req.Footnotes = []literature.Footnote{{ID: 1, Text: "catatan"}}

	_, _ = svc.Create(context.Background(), req)

	if string(sent.Footnotes) != `[{"id":1,"text":"catatan"}]` {
		t.Errorf("footnotes = %s, want the JSON list", sent.Footnotes)
	}
}

func TestCreate_NoFootnotesAreStoredAsEmptyList(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateLiteratureParams
	expectCreateEcho(querier, &sent)

	_, _ = svc.Create(context.Background(), validRequest())

	if string(sent.Footnotes) != `[]` {
		t.Errorf("footnotes = %s, want []", sent.Footnotes)
	}
}

func TestCreate_UniqueViolationIsSlugTaken(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().CreateLiterature(gomock.Any(), gomock.Any()).Return(db.Literature{}, &pgconn.PgError{Code: "23505"})

	_, err := svc.Create(context.Background(), validRequest())

	if !errors.Is(err, literature.ErrSlugTaken) {
		t.Errorf("err = %v, want ErrSlugTaken", err)
	}
}

func TestCreate_OtherDatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().CreateLiterature(gomock.Any(), gomock.Any()).Return(db.Literature{}, dbErr)

	_, err := svc.Create(context.Background(), validRequest())

	if !errors.Is(err, dbErr) || errors.Is(err, literature.ErrSlugTaken) {
		t.Errorf("err = %v, want a wrapped database error, not ErrSlugTaken", err)
	}
}

// expectUpdateEcho MAKES THE MOCKED DATABASE REPORT THE PARAMS IT RECEIVES AND RETURN A ROW
func expectUpdateEcho(querier *mock.MockQuerier, sent *db.UpdateLiteratureParams) {
	querier.EXPECT().UpdateLiterature(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.UpdateLiteratureParams) (db.Literature, error) {
			*sent = p
			return db.Literature{ID: p.ID, Slug: p.Slug, TitleJa: p.TitleJa, Body: p.Body, Footnotes: p.Footnotes, Status: p.Status, PublishedAt: p.PublishedAt}, nil
		})
}

func TestUpdate_DraftStaysDraftWithoutPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "draft"}, nil)
	var sent db.UpdateLiteratureParams
	expectUpdateEcho(querier, &sent)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.PublishedAt != nil {
		t.Errorf("published_at = %v, want nil for a draft", sent.PublishedAt)
	}
}

func TestUpdate_FirstPublishSetsPublishedAtToNow(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "draft"}, nil)
	var sent db.UpdateLiteratureParams
	expectUpdateEcho(querier, &sent)
	before := time.Now().UTC().Add(-time.Second)
	req := validRequest()
	req.Status = literature.StatusPublished

	_, err := svc.Update(context.Background(), 7, req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.PublishedAt == nil || sent.PublishedAt.Before(before) {
		t.Errorf("published_at = %v, want a time close to now", sent.PublishedAt)
	}
}

func TestUpdate_EditingPublishedKeepsPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "published", PublishedAt: &first}, nil)
	var sent db.UpdateLiteratureParams
	expectUpdateEcho(querier, &sent)
	req := validRequest()
	req.Status = literature.StatusPublished

	_, _ = svc.Update(context.Background(), 7, req)

	if sent.PublishedAt == nil || !sent.PublishedAt.Equal(first) {
		t.Errorf("published_at = %v, want the first time %v", sent.PublishedAt, first)
	}
}

func TestUpdate_UnpublishKeepsPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "published", PublishedAt: &first}, nil)
	var sent db.UpdateLiteratureParams
	expectUpdateEcho(querier, &sent)

	_, _ = svc.Update(context.Background(), 7, validRequest())

	if sent.Status != "draft" || sent.PublishedAt == nil || !sent.PublishedAt.Equal(first) {
		t.Errorf("status/published_at = %q/%v, want draft with the first time kept", sent.Status, sent.PublishedAt)
	}
}

func TestUpdate_SlugCanChangeWhileNeverPublished(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "old-slug", Status: "draft"}, nil)
	var sent db.UpdateLiteratureParams
	expectUpdateEcho(querier, &sent)

	got, err := svc.Update(context.Background(), 7, validRequest())

	if err != nil || got.Slug != "ningen-shikkaku" {
		t.Errorf("slug = %q, err %v, want the new slug saved", got.Slug, err)
	}
}

func TestUpdate_SlugIsLockedOnceItWasPublished(t *testing.T) {
	svc, querier := newService(t)
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "old-slug", Status: "published", PublishedAt: &first}, nil)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, literature.ErrSlugLocked) {
		t.Errorf("err = %v, want ErrSlugLocked", err)
	}
}

func TestUpdate_SlugStaysLockedAfterBackToDraft(t *testing.T) {
	svc, querier := newService(t)
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "old-slug", Status: "draft", PublishedAt: &first}, nil)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, literature.ErrSlugLocked) {
		t.Errorf("err = %v, want ErrSlugLocked", err)
	}
}

func TestUpdate_PassesIDAndAllColumnsToQuery(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "draft"}, nil)
	var sent db.UpdateLiteratureParams
	expectUpdateEcho(querier, &sent)
	req := validRequest()
	req.OriginalAuthor = strPtr("太宰治")
	req.Year = int16Ptr(1948)
	req.Body = "本文[^1]"
	req.Footnotes = []literature.Footnote{{ID: 1, Text: "catatan"}}

	_, _ = svc.Update(context.Background(), 7, req)

	if sent.ID != 7 || sent.Body != "本文[^1]" || !sent.Year.Valid || sent.Year.Int16 != 1948 || sent.OriginalAuthor.String != "太宰治" {
		t.Errorf("params = %+v, want id, body, year and author passed through", sent)
	}
	if string(sent.Footnotes) != `[{"id":1,"text":"catatan"}]` {
		t.Errorf("footnotes = %s, want the JSON list", sent.Footnotes)
	}
}

func TestUpdate_UnsentOptionalColumnsBecomeNull(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "draft"}, nil)
	var sent db.UpdateLiteratureParams
	expectUpdateEcho(querier, &sent)

	_, _ = svc.Update(context.Background(), 7, validRequest())

	if sent.TitleID.Valid || sent.OriginalAuthor.Valid || sent.Year.Valid || sent.AozoraUrl.Valid || sent.CoverUrl.Valid {
		t.Errorf("params = %+v, want NULL for every optional column", sent)
	}
	if string(sent.Footnotes) != `[]` {
		t.Errorf("footnotes = %s, want []", sent.Footnotes)
	}
}

func TestUpdate_UnknownIDIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(9)).Return(db.Literature{}, pgx.ErrNoRows)

	_, err := svc.Update(context.Background(), 9, validRequest())

	if !errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdate_DeletedBetweenGetAndUpdateIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "draft"}, nil)
	querier.EXPECT().UpdateLiterature(gomock.Any(), gomock.Any()).Return(db.Literature{}, pgx.ErrNoRows)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdate_UniqueViolationIsSlugTaken(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "old-slug", Status: "draft"}, nil)
	querier.EXPECT().UpdateLiterature(gomock.Any(), gomock.Any()).Return(db.Literature{}, &pgconn.PgError{Code: "23505"})

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, literature.ErrSlugTaken) {
		t.Errorf("err = %v, want ErrSlugTaken", err)
	}
}

func TestUpdate_GetDatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{}, dbErr)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, dbErr) || errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want a wrapped database error, not ErrNotFound", err)
	}
}

func TestUpdate_UpdateDatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(7)).Return(db.Literature{ID: 7, Slug: "ningen-shikkaku", Status: "draft"}, nil)
	querier.EXPECT().UpdateLiterature(gomock.Any(), gomock.Any()).Return(db.Literature{}, dbErr)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, dbErr) || errors.Is(err, literature.ErrSlugTaken) {
		t.Errorf("err = %v, want a wrapped database error", err)
	}
}

func TestDelete_RemovesDraft(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftLiterature(gomock.Any(), int64(4)).Return(int64(1), nil)

	err := svc.Delete(context.Background(), 4)

	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestDelete_NothingDeletedAndLiteratureMissingIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftLiterature(gomock.Any(), int64(4)).Return(int64(0), nil)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{}, pgx.ErrNoRows)

	err := svc.Delete(context.Background(), 4)

	if !errors.Is(err, literature.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDelete_NothingDeletedAndLiteratureExistsIsPublished(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftLiterature(gomock.Any(), int64(4)).Return(int64(0), nil)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{ID: 4, Status: "published"}, nil)

	err := svc.Delete(context.Background(), 4)

	if !errors.Is(err, literature.ErrPublished) {
		t.Errorf("err = %v, want ErrPublished", err)
	}
}

func TestDelete_DeleteErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().DeleteDraftLiterature(gomock.Any(), int64(4)).Return(int64(0), dbErr)

	err := svc.Delete(context.Background(), 4)

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap %v", err, dbErr)
	}
}

func TestDelete_LookupErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().DeleteDraftLiterature(gomock.Any(), int64(4)).Return(int64(0), nil)
	querier.EXPECT().GetLiteratureByID(gomock.Any(), int64(4)).Return(db.Literature{}, dbErr)

	err := svc.Delete(context.Background(), 4)

	if !errors.Is(err, dbErr) || errors.Is(err, literature.ErrNotFound) || errors.Is(err, literature.ErrPublished) {
		t.Errorf("err = %v, want a wrapped database error", err)
	}
}

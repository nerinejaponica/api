package literature_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/literature"
	"github.com/nerinejaponica/api/test/mock"
)

// newService BUILDS A SERVICE ON TOP OF A MOCKED DATABASE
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

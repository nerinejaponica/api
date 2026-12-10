package post_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/post"
	"github.com/nerinejaponica/api/test/mock"
)

// newService BUILDS A SERVICE ON TOP OF A MOCKED DATABASE
func expectNoTags(querier *mock.MockQuerier) {
	querier.EXPECT().ListPostTags(gomock.Any(), gomock.Any()).Return(nil, nil)
}

func newService(t *testing.T) (*post.Service, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return post.NewService(querier), querier
}

func TestListPublished_MapsRowsToResponses(t *testing.T) {
	svc, querier := newService(t)
	publishedAt := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListPublishedPosts(gomock.Any(), gomock.Any()).Return([]db.ListPublishedPostsRow{
		{
			ID: 1, Slug: "belajar-keigo", Title: "Belajar Keigo", Status: "published", PublishedAt: &publishedAt,
			Excerpt: pgtype.Text{String: "Pengantar bahasa sopan", Valid: true},
		},
	}, nil)

	got, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 20})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 1 || got.Data[0].Slug != "belajar-keigo" || got.Data[0].Title != "Belajar Keigo" {
		t.Fatalf("got %+v, want one post belajar-keigo", got.Data)
	}
	if got.Data[0].Excerpt == nil || *got.Data[0].Excerpt != "Pengantar bahasa sopan" {
		t.Errorf("excerpt = %v, want Pengantar bahasa sopan", got.Data[0].Excerpt)
	}
	if got.Data[0].CoverURL != nil {
		t.Errorf("cover_url = %v, want nil for NULL column", got.Data[0].CoverURL)
	}
	if got.NextCursor != nil {
		t.Errorf("next_cursor = %v, want nil on the last page", *got.NextCursor)
	}
}

func TestListPublished_FirstPageSendsNoCursorAndFetchesOneExtraRow(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ListPublishedPostsParams
	querier.EXPECT().ListPublishedPosts(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListPublishedPostsParams) ([]db.ListPublishedPostsRow, error) {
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
	var sent db.ListPublishedPostsParams
	querier.EXPECT().ListPublishedPosts(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListPublishedPostsParams) ([]db.ListPublishedPostsRow, error) {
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
	querier.EXPECT().ListPublishedPosts(gomock.Any(), gomock.Any()).Return([]db.ListPublishedPostsRow{
		{ID: 3, Slug: "c", PublishedAt: &at},
		{ID: 2, Slug: "b", PublishedAt: &at},
		{ID: 1, Slug: "a", PublishedAt: &at},
	}, nil)

	got, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 2})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 2 || got.Data[1].Slug != "b" {
		t.Errorf("data = %+v, want posts c and b only", got.Data)
	}
	if got.NextCursor == nil {
		t.Error("next_cursor = nil, want a cursor because another page exists")
	}
}

func TestListPublished_DatabaseErrorIsReturned(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListPublishedPosts(gomock.Any(), gomock.Any()).Return(nil, errors.New("connection lost"))

	_, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 20})

	if err == nil {
		t.Fatal("err = nil, want the database error")
	}
}

func TestGetPublishedBySlug_ReturnsDetail(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetPublishedPostBySlug(gomock.Any(), "belajar-keigo").Return(db.Post{
		ID: 1, Slug: "belajar-keigo", Title: "Belajar Keigo", Body: "Isi tulisan", Status: "published",
	}, nil)

	got, err := svc.GetPublishedBySlug(context.Background(), "belajar-keigo")

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.Slug != "belajar-keigo" || got.Body != "Isi tulisan" {
		t.Errorf("got %+v, want post belajar-keigo with its body", got)
	}
}

func TestGetPublishedBySlug_NoRowsIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPublishedPostBySlug(gomock.Any(), "missing").Return(db.Post{}, pgx.ErrNoRows)

	_, err := svc.GetPublishedBySlug(context.Background(), "missing")

	if !errors.Is(err, post.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetPublishedBySlug_DatabaseErrorIsReturned(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPublishedPostBySlug(gomock.Any(), "x").Return(db.Post{}, errors.New("connection lost"))

	_, err := svc.GetPublishedBySlug(context.Background(), "x")

	if err == nil || errors.Is(err, post.ErrNotFound) {
		t.Errorf("err = %v, want a database error that is not ErrNotFound", err)
	}
}

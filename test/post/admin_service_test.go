package post_test

import (
	"context"
	"errors"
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

func TestListAdmin_MapsDraftAndPublishedRows(t *testing.T) {
	svc, querier := newService(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListAdminPosts(gomock.Any(), gomock.Any()).Return([]db.ListAdminPostsRow{
		{ID: 2, Slug: "draft", Title: "Draft", Status: "draft"},
		{ID: 1, Slug: "live", Title: "Live", Status: "published", PublishedAt: &at},
	}, nil)

	got, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 20})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 2 || got.Data[0].PublishedAt != nil || got.Data[1].PublishedAt == nil {
		t.Errorf("data = %+v, want a draft then a published post", got.Data)
	}
	if got.NextCursor != nil {
		t.Errorf("next_cursor = %v, want nil on the last page", *got.NextCursor)
	}
}

func TestListAdmin_SendsOnlyTheIDOfTheCursor(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ListAdminPostsParams
	querier.EXPECT().ListAdminPosts(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListAdminPostsParams) ([]db.ListAdminPostsRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListAdmin(context.Background(), httpx.Page{Limit: 5, Cursor: &httpx.Cursor{ID: 9}})

	if sent.PageSize != 6 || !sent.CursorID.Valid || sent.CursorID.Int64 != 9 {
		t.Errorf("params = %+v, want page size 6 and cursor id 9", sent)
	}
}

func TestListAdmin_NextCursorHoldsTheIDOnly(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListAdminPosts(gomock.Any(), gomock.Any()).Return([]db.ListAdminPostsRow{
		{ID: 3}, {ID: 2}, {ID: 1},
	}, nil)

	got, _ := svc.ListAdmin(context.Background(), httpx.Page{Limit: 2})

	cursor, err := httpx.DecodeCursor(*got.NextCursor)
	if err != nil || cursor.ID != 2 || cursor.PublishedAt != nil {
		t.Errorf("cursor = %+v err = %v, want id 2 without published time", cursor, err)
	}
}

func TestListAdmin_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().ListAdminPosts(gomock.Any(), gomock.Any()).Return(nil, boom)

	_, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 20})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error wrapped", err)
	}
}

func TestGetByID_ReturnsPostOfAnyStatus(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(4)).Return(db.Post{ID: 4, Slug: "draft", Status: "draft", Body: "isi"}, nil)

	got, err := svc.GetByID(context.Background(), 4)

	if err != nil || got.ID != 4 || got.Status != "draft" || got.Body != "isi" {
		t.Errorf("got %+v err = %v, want the draft post", got, err)
	}
}

func TestGetByID_NoRowsIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(4)).Return(db.Post{}, pgx.ErrNoRows)

	_, err := svc.GetByID(context.Background(), 4)

	if !errors.Is(err, post.ErrNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestGetByID_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().GetPostByID(gomock.Any(), int64(4)).Return(db.Post{}, boom)

	_, err := svc.GetByID(context.Background(), 4)

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error wrapped", err)
	}
}

// expectCreateEcho MAKES THE MOCKED DATABASE KEEP THE SENT PARAMS AND RETURN THEM AS A POST
func expectCreateEcho(querier *mock.MockQuerier, sent *db.CreatePostParams) {
	querier.EXPECT().CreatePost(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.CreatePostParams) (db.Post, error) {
			*sent = p
			return db.Post{
				ID: 1, Slug: p.Slug, Title: p.Title, Excerpt: p.Excerpt, CoverUrl: p.CoverUrl,
				Body: p.Body, Status: p.Status, PublishedAt: p.PublishedAt,
			}, nil
		})
}

func TestCreate_DraftHasNoPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreatePostParams
	expectCreateEcho(querier, &sent)

	got, err := svc.Create(context.Background(), post.SaveRequest{Slug: "a", Title: "A", Status: "draft"})

	if err != nil || got.PublishedAt != nil || sent.PublishedAt != nil {
		t.Errorf("got %+v err = %v, want a draft without published_at", got, err)
	}
}

func TestCreate_PublishedSetsPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreatePostParams
	expectCreateEcho(querier, &sent)

	got, err := svc.Create(context.Background(), post.SaveRequest{Slug: "a", Title: "A", Status: "published"})

	if err != nil || got.PublishedAt == nil {
		t.Errorf("got %+v err = %v, want published_at set", got, err)
	}
}

func TestCreate_MapsOptionalColumns(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreatePostParams
	expectCreateEcho(querier, &sent)
	excerpt := "ringkasan"

	_, err := svc.Create(context.Background(), post.SaveRequest{Slug: "a", Title: "A", Excerpt: &excerpt, Body: "isi", Status: "draft"})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.Excerpt != (pgtype.Text{String: "ringkasan", Valid: true}) || sent.CoverUrl.Valid || sent.Body != "isi" {
		t.Errorf("params = %+v, want excerpt set, cover_url NULL and body kept", sent)
	}
}

func TestCreate_UniqueViolationIsSlugTaken(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().CreatePost(gomock.Any(), gomock.Any()).Return(db.Post{}, &pgconn.PgError{Code: "23505"})

	_, err := svc.Create(context.Background(), post.SaveRequest{Slug: "a", Title: "A", Status: "draft"})

	if !errors.Is(err, post.ErrSlugTaken) {
		t.Errorf("err = %v, want slug taken", err)
	}
}

func TestCreate_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().CreatePost(gomock.Any(), gomock.Any()).Return(db.Post{}, boom)

	_, err := svc.Create(context.Background(), post.SaveRequest{Slug: "a", Title: "A", Status: "draft"})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error wrapped", err)
	}
}

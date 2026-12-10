package post_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/post"
	"github.com/nerinejaponica/api/test/mock"
)

// expectUpdateEcho MAKES THE MOCKED DATABASE KEEP THE SENT PARAMS AND RETURN THEM AS A POST
func expectUpdateEcho(querier *mock.MockQuerier, sent *db.UpdatePostParams) {
	querier.EXPECT().UpdatePost(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.UpdatePostParams) (db.Post, error) {
			*sent = p
			return db.Post{
				ID: p.ID, Slug: p.Slug, Title: p.Title, Excerpt: p.Excerpt, CoverUrl: p.CoverUrl,
				Body: p.Body, Status: p.Status, PublishedAt: p.PublishedAt,
			}, nil
		})
}

func updateRequest(status string) post.SaveRequest {
	return post.SaveRequest{Slug: "belajar-keigo", Title: "Belajar Keigo", Status: status}
}

func TestUpdate_ReplacesColumnsAndOptionalOnesBecomeNull(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "belajar-keigo", Status: "draft"}, nil)
	var sent db.UpdatePostParams
	expectUpdateEcho(querier, &sent)
	req := updateRequest("draft")
	req.Body = "isi baru"

	got, err := svc.Update(context.Background(), 5, req)

	if err != nil || got.ID != 5 || got.Body != "isi baru" {
		t.Fatalf("got %+v err = %v, want the updated post", got, err)
	}
	if sent.ID != 5 || sent.Excerpt.Valid || sent.CoverUrl.Valid {
		t.Errorf("params = %+v, want id 5 and NULL optional columns", sent)
	}
}

func TestUpdate_FirstPublishSetsPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "belajar-keigo", Status: "draft"}, nil)
	var sent db.UpdatePostParams
	expectUpdateEcho(querier, &sent)

	_, err := svc.Update(context.Background(), 5, updateRequest("published"))

	if err != nil || sent.PublishedAt == nil {
		t.Errorf("published_at = %v err = %v, want a time on first publish", sent.PublishedAt, err)
	}
}

func TestUpdate_RepublishKeepsFirstPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "belajar-keigo", Status: "draft", PublishedAt: &first}, nil)
	var sent db.UpdatePostParams
	expectUpdateEcho(querier, &sent)

	_, err := svc.Update(context.Background(), 5, updateRequest("published"))

	if err != nil || sent.PublishedAt == nil || !sent.PublishedAt.Equal(first) {
		t.Errorf("published_at = %v err = %v, want %v kept", sent.PublishedAt, err, first)
	}
}

func TestUpdate_UnpublishKeepsPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "belajar-keigo", Status: "published", PublishedAt: &first}, nil)
	var sent db.UpdatePostParams
	expectUpdateEcho(querier, &sent)

	_, err := svc.Update(context.Background(), 5, updateRequest("draft"))

	if err != nil || sent.PublishedAt == nil || !sent.PublishedAt.Equal(first) {
		t.Errorf("published_at = %v err = %v, want %v kept", sent.PublishedAt, err, first)
	}
}

func TestUpdate_SlugIsLockedAfterFirstPublish(t *testing.T) {
	svc, querier := newService(t)
	first := time.Now()
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "slug-lama", Status: "draft", PublishedAt: &first}, nil)

	_, err := svc.Update(context.Background(), 5, updateRequest("draft"))

	if !errors.Is(err, post.ErrSlugLocked) {
		t.Errorf("err = %v, want slug locked", err)
	}
}

func TestUpdate_SameSlugOfPublishedPostIsAllowed(t *testing.T) {
	svc, querier := newService(t)
	expectNoTags(querier)
	first := time.Now()
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "belajar-keigo", Status: "published", PublishedAt: &first}, nil)
	var sent db.UpdatePostParams
	expectUpdateEcho(querier, &sent)

	_, err := svc.Update(context.Background(), 5, updateRequest("published"))

	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestUpdate_UnknownIDIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{}, pgx.ErrNoRows)

	_, err := svc.Update(context.Background(), 5, updateRequest("draft"))

	if !errors.Is(err, post.ErrNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestUpdate_PostDeletedBetweenGetAndUpdateIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "belajar-keigo"}, nil)
	querier.EXPECT().UpdatePost(gomock.Any(), gomock.Any()).Return(db.Post{}, pgx.ErrNoRows)

	_, err := svc.Update(context.Background(), 5, updateRequest("draft"))

	if !errors.Is(err, post.ErrNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestUpdate_UniqueViolationIsSlugTaken(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "slug-lama"}, nil)
	querier.EXPECT().UpdatePost(gomock.Any(), gomock.Any()).Return(db.Post{}, &pgconn.PgError{Code: "23505"})

	_, err := svc.Update(context.Background(), 5, updateRequest("draft"))

	if !errors.Is(err, post.ErrSlugTaken) {
		t.Errorf("err = %v, want slug taken", err)
	}
}

func TestUpdate_GetErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{}, boom)

	_, err := svc.Update(context.Background(), 5, updateRequest("draft"))

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error wrapped", err)
	}
}

func TestUpdate_UpdateErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Slug: "belajar-keigo"}, nil)
	querier.EXPECT().UpdatePost(gomock.Any(), gomock.Any()).Return(db.Post{}, boom)

	_, err := svc.Update(context.Background(), 5, updateRequest("draft"))

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error wrapped", err)
	}
}

func TestDelete_DraftIsDeleted(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(1), nil)

	err := svc.Delete(context.Background(), 5)

	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestDelete_UnknownIDIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(0), nil)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{}, pgx.ErrNoRows)

	err := svc.Delete(context.Background(), 5)

	if !errors.Is(err, post.ErrNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestDelete_PublishedPostIsRefused(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(0), nil)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{ID: 5, Status: "published"}, nil)

	err := svc.Delete(context.Background(), 5)

	if !errors.Is(err, post.ErrPublished) {
		t.Errorf("err = %v, want published", err)
	}
}

func TestDelete_DeleteErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(0), boom)

	err := svc.Delete(context.Background(), 5)

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error wrapped", err)
	}
}

func TestDelete_LookupErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().DeleteDraftPost(gomock.Any(), int64(5)).Return(int64(0), nil)
	querier.EXPECT().GetPostByID(gomock.Any(), int64(5)).Return(db.Post{}, boom)

	err := svc.Delete(context.Background(), 5)

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error wrapped", err)
	}
}

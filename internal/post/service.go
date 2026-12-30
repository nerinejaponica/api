package post

import (
	"context"
	"errors"
	"fmt"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/publish"
	"github.com/nerinejaponica/api/internal/tag"
)

var (
	ErrNotFound   = errors.New(constant.MsgPostNotFound)
	ErrSlugTaken  = errors.New(constant.MsgSlugTaken)
	ErrSlugLocked = errors.New(constant.MsgPostSlugLocked)
	ErrPublished  = errors.New(constant.MsgPostPublished)
)

type Service struct {
	q db.Querier

	// Tags REPLACES THE TAGS OF A POST
	Tags tag.Content
}

func NewService(q db.Querier) *Service {
	return &Service{q: q, Tags: tag.Content{
		List:     q.ListPostTags,
		NotFound: httpx.NotFound(ErrNotFound, constant.MsgPostNotFound),
		Exists: func(ctx context.Context, id int64) error {
			_, err := q.GetPostByID(ctx, id)
			return err
		},
		Replace: func(ctx context.Context, id int64, tagIDs []int64) (int64, error) {
			return q.ReplacePostTags(ctx, db.ReplacePostTagsParams{PostID: id, TagIds: tagIDs})
		},
	}}
}

func (s *Service) ListPublished(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// GET PUBLISHED POSTS FROM DATABASE
	size, publishedAt, id := dbx.Keyset(page)
	rows, err := s.q.ListPublishedPosts(ctx, db.ListPublishedPostsParams{PageSize: size, CursorPublishedAt: publishedAt, CursorID: id})
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list published posts: %w", err)
	}
	// MAP ROWS INTO RESPONSES, CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR
	return httpx.MapPage(rows, page.Limit, toResponse, publishedCursor), nil
}

// publishedCursor POINTS TO THE LAST POST OF A PUBLIC PAGE
func publishedCursor(r Response) httpx.Cursor {
	return httpx.Cursor{PublishedAt: r.PublishedAt, ID: r.ID}
}

func (s *Service) GetPublishedBySlug(ctx context.Context, slug string) (DetailResponse, error) {
	// GET PUBLISHED POST FROM DATABASE
	row, err := s.q.GetPublishedPostBySlug(ctx, slug)
	err = dbx.Found("get post by slug", err, ErrNotFound)
	if err != nil {
		return DetailResponse{}, err
	}
	return s.detail(ctx, row)
}

func (s *Service) ListAdmin(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// GET POSTS FROM DATABASE, ALL STATUSES UNLESS page.Status IS SET, THE CURSOR HOLDS THE ID ONLY
	size, _, id := dbx.Keyset(page)
	rows, err := s.q.ListAdminPosts(ctx, db.ListAdminPostsParams{PageSize: size, CursorID: id, Status: dbx.Text(page.Status)})
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list admin posts: %w", err)
	}
	// MAP ROWS INTO RESPONSES, CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR
	return httpx.MapPage(rows, page.Limit, toAdminResponse, idCursor), nil
}

// idCursor POINTS TO THE LAST POST OF AN ADMIN PAGE
func idCursor(r Response) httpx.Cursor {
	return httpx.Cursor{ID: r.ID}
}

func (s *Service) GetByID(ctx context.Context, id int64) (DetailResponse, error) {
	// GET POST OF ANY STATUS FROM DATABASE
	row, err := s.q.GetPostByID(ctx, id)
	err = dbx.Found("get post by id", err, ErrNotFound)
	if err != nil {
		return DetailResponse{}, err
	}
	return s.detail(ctx, row)
}

func (s *Service) Create(ctx context.Context, req SaveRequest) (DetailResponse, error) {
	// INSERT POST INTO DATABASE, PUBLISHED TIME IS SET ONLY WHEN STATUS IS PUBLISHED
	row, err := s.q.CreatePost(ctx, db.CreatePostParams{
		Slug:        req.Slug,
		Title:       req.Title,
		Excerpt:     dbx.Text(req.Excerpt),
		CoverUrl:    dbx.Text(req.CoverURL),
		Body:        req.Body,
		Status:      req.Status,
		PublishedAt: publish.At(nil, req.Status),
	})
	// TREAT UNIQUE VIOLATION AS SLUG TAKEN
	err = dbx.Saved("create post", err, nil, ErrSlugTaken)
	if err != nil {
		return DetailResponse{}, err
	}
	// A NEW POST HAS NO TAGS YET
	return toDetail(row, []tag.Response{}), nil
}

// Update REPLACES EVERY COLUMN OF A POST, OPTIONAL COLUMNS NOT SENT BECOME NULL
func (s *Service) Update(ctx context.Context, id int64, req SaveRequest) (DetailResponse, error) {
	// GET CURRENT POST, IT DECIDES THE SLUG LOCK AND THE PUBLISHED TIME
	current, err := s.q.GetPostByID(ctx, id)
	err = dbx.Found("get post for update", err, ErrNotFound)
	if err != nil {
		return DetailResponse{}, err
	}

	// LOCK THE SLUG ONCE THE POST HAS BEEN PUBLISHED, BECAUSE PUBLIC LINKS USE IT
	if publish.SlugLocked(current.PublishedAt, current.Slug, req.Slug) {
		return DetailResponse{}, ErrSlugLocked
	}

	// REPLACE COLUMNS, THE POST CAN BE DELETED BETWEEN THE GET AND THE UPDATE
	row, err := s.q.UpdatePost(ctx, db.UpdatePostParams{
		ID:          id,
		Slug:        req.Slug,
		Title:       req.Title,
		Excerpt:     dbx.Text(req.Excerpt),
		CoverUrl:    dbx.Text(req.CoverURL),
		Body:        req.Body,
		Status:      req.Status,
		PublishedAt: publish.At(current.PublishedAt, req.Status),
	})
	err = dbx.Saved("update post", err, ErrNotFound, ErrSlugTaken)
	if err != nil {
		return DetailResponse{}, err
	}
	return s.detail(ctx, row)
}

// detail ADDS THE TAGS THE POST HAS TO ITS ROW
func (s *Service) detail(ctx context.Context, row db.Post) (DetailResponse, error) {
	tags, err := s.Tags.Current(ctx, row.ID)
	if err != nil {
		return DetailResponse{}, err
	}
	return toDetail(row, tags), nil
}

// Delete REMOVES A POST THAT IS NOT PUBLISHED, PUBLIC LINKS USE THE SLUG, SO A PUBLISHED ONE MUST BE UNPUBLISHED FIRST
func (s *Service) Delete(ctx context.Context, id int64) error {
	return publish.DeleteDraft(ctx, id, "post", s.q.DeleteDraftPost, s.q.GetPostByID, ErrNotFound, ErrPublished)
}

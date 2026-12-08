package post

import (
	"context"
	"errors"
	"fmt"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
)

var ErrNotFound = errors.New(constant.MsgPostNotFound)

type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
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
	return toDetail(row), nil
}

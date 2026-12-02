package literature

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
)

var ErrNotFound = errors.New(constant.MsgLiteratureNotFound)

type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

func (s *Service) ListPublished(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// BUILD QUERY PARAMS, FETCH ONE EXTRA ROW TO KNOW IF ANOTHER PAGE EXISTS
	params := db.ListPublishedLiteratureParams{PageSize: int32(page.Limit + 1)}
	if page.Cursor != nil {
		params.CursorPublishedAt = page.Cursor.PublishedAt
		params.CursorID = pgtype.Int8{Int64: page.Cursor.ID, Valid: true}
	}

	// GET PUBLISHED LITERATURE FROM DATABASE
	rows, err := s.q.ListPublishedLiterature(ctx, params)
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list published literature: %w", err)
	}
	// MAP ROWS INTO RESPONSES
	items := make([]Response, 0, len(rows))
	for _, row := range rows {
		items = append(items, toResponse(row))
	}
	// CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR
	return httpx.NewListResponse(items, page.Limit, func(r Response) httpx.Cursor {
		return httpx.Cursor{PublishedAt: r.PublishedAt, ID: r.ID}
	}), nil
}

func (s *Service) GetPublishedBySlug(ctx context.Context, slug string) (DetailResponse, error) {
	// GET PUBLISHED LITERATURE FROM DATABASE
	row, err := s.q.GetPublishedLiteratureBySlug(ctx, slug)
	// TREAT NO ROWS AS NOT FOUND
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailResponse{}, ErrNotFound
	}
	if err != nil {
		return DetailResponse{}, fmt.Errorf("get literature by slug: %w", err)
	}
	return toDetail(row), nil
}

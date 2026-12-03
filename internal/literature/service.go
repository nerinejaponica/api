package literature

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
)

var (
	ErrNotFound  = errors.New(constant.MsgLiteratureNotFound)
	ErrSlugTaken = errors.New(constant.MsgSlugTaken)
)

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

func (s *Service) ListAdmin(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// BUILD QUERY PARAMS, FETCH ONE EXTRA ROW TO KNOW IF ANOTHER PAGE EXISTS
	params := db.ListAdminLiteratureParams{PageSize: int32(page.Limit + 1)}
	if page.Cursor != nil {
		params.CursorID = pgtype.Int8{Int64: page.Cursor.ID, Valid: true}
	}

	// GET LITERATURE OF ALL STATUSES FROM DATABASE
	rows, err := s.q.ListAdminLiterature(ctx, params)
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list admin literature: %w", err)
	}
	// MAP ROWS INTO RESPONSES
	items := make([]Response, 0, len(rows))
	for _, row := range rows {
		items = append(items, toResponse(db.ListPublishedLiteratureRow(row)))
	}
	// CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR FROM ID ONLY
	return httpx.NewListResponse(items, page.Limit, func(r Response) httpx.Cursor {
		return httpx.Cursor{ID: r.ID}
	}), nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (DetailResponse, error) {
	// GET LITERATURE OF ANY STATUS FROM DATABASE
	row, err := s.q.GetLiteratureByID(ctx, id)
	// TREAT NO ROWS AS NOT FOUND
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailResponse{}, ErrNotFound
	}
	if err != nil {
		return DetailResponse{}, fmt.Errorf("get literature by id: %w", err)
	}
	return toDetail(row), nil
}

func (s *Service) Create(ctx context.Context, req SaveRequest) (DetailResponse, error) {
	// SET PUBLISHED TIME ONLY WHEN STATUS IS PUBLISHED
	var publishedAt *time.Time
	if req.Status == StatusPublished {
		now := time.Now().UTC()
		publishedAt = &now
	}
	// FOOTNOTES ARE STORED AS A JSON LIST
	footnotes, err := footnotesJSON(req)
	if err != nil {
		return DetailResponse{}, fmt.Errorf("encode footnotes: %w", err)
	}

	// INSERT LITERATURE INTO DATABASE
	row, err := s.q.CreateLiterature(ctx, db.CreateLiteratureParams{
		Slug:           req.Slug,
		TitleJa:        req.TitleJA,
		TitleID:        dbx.Text(req.TitleID),
		OriginalAuthor: dbx.Text(req.OriginalAuthor),
		Year:           dbx.Int2(req.Year),
		AozoraUrl:      dbx.Text(req.AozoraURL),
		CoverUrl:       dbx.Text(req.CoverURL),
		Body:           req.Body,
		Footnotes:      footnotes,
		Status:         req.Status,
		PublishedAt:    publishedAt,
	})
	// TREAT UNIQUE VIOLATION AS SLUG TAKEN
	if dbx.IsUniqueViolation(err) {
		return DetailResponse{}, ErrSlugTaken
	}
	if err != nil {
		return DetailResponse{}, fmt.Errorf("create literature: %w", err)
	}
	return toDetail(row), nil
}

// footnotesJSON ENCODES THE SENT FOOTNOTES, AN EMPTY LIST BECOMES []
func footnotesJSON(req SaveRequest) ([]byte, error) {
	if len(req.Footnotes) == 0 {
		return []byte(emptyFootnotes), nil
	}
	return json.Marshal(req.Footnotes)
}

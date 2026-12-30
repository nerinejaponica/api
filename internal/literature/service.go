package literature

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/publish"
	"github.com/nerinejaponica/api/internal/tag"
)

var (
	ErrNotFound   = errors.New(constant.MsgLiteratureNotFound)
	ErrSlugTaken  = errors.New(constant.MsgSlugTaken)
	ErrSlugLocked = errors.New(constant.MsgLiteratureSlugLocked)
	ErrPublished  = errors.New(constant.MsgLiteraturePublished)
)

type Service struct {
	q db.Querier

	// Tags REPLACES THE TAGS OF A LITERATURE
	Tags tag.Content
}

func NewService(q db.Querier) *Service {
	return &Service{q: q, Tags: tag.Content{
		NotFound: httpx.NotFound(ErrNotFound, constant.MsgLiteratureNotFound),
		Replace: func(ctx context.Context, id int64, tagIDs []int64) (int64, error) {
			return q.ReplaceLiteratureTags(ctx, db.ReplaceLiteratureTagsParams{LiteratureID: id, TagIds: tagIDs})
		},
		Exists: func(ctx context.Context, id int64) error {
			_, err := q.GetLiteratureByID(ctx, id)
			return err
		},
		List: q.ListLiteratureTags,
	}}
}

func (s *Service) ListPublished(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// GET PUBLISHED LITERATURE FROM DATABASE
	size, publishedAt, id := dbx.Keyset(page)
	rows, err := s.q.ListPublishedLiterature(ctx, db.ListPublishedLiteratureParams{PageSize: size, CursorPublishedAt: publishedAt, CursorID: id})
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list published literature: %w", err)
	}
	// MAP ROWS INTO RESPONSES, CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR
	return httpx.MapPage(rows, page.Limit, toResponse, publishedCursor), nil
}

func (s *Service) GetPublishedBySlug(ctx context.Context, slug string) (DetailResponse, error) {
	// GET PUBLISHED LITERATURE FROM DATABASE
	row, err := s.q.GetPublishedLiteratureBySlug(ctx, slug)
	err = dbx.Found("get literature by slug", err, ErrNotFound)
	if err != nil {
		return DetailResponse{}, err
	}
	return s.detail(ctx, row)
}

func (s *Service) ListAdmin(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// GET LITERATURE FROM DATABASE, ALL STATUSES UNLESS page.Status IS SET, THE CURSOR HOLDS THE ID ONLY
	size, _, id := dbx.Keyset(page)
	rows, err := s.q.ListAdminLiterature(ctx, db.ListAdminLiteratureParams{PageSize: size, CursorID: id, Status: dbx.Text(page.Status)})
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list admin literature: %w", err)
	}
	// MAP ROWS INTO RESPONSES, CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR
	return httpx.MapPage(rows, page.Limit, toAdminResponse, idCursor), nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (DetailResponse, error) {
	// GET LITERATURE OF ANY STATUS FROM DATABASE
	row, err := s.q.GetLiteratureByID(ctx, id)
	err = dbx.Found("get literature by id", err, ErrNotFound)
	if err != nil {
		return DetailResponse{}, err
	}
	return s.detail(ctx, row)
}

func (s *Service) Create(ctx context.Context, req SaveRequest) (DetailResponse, error) {
	// FOOTNOTES ARE STORED AS A JSON LIST
	footnotes, err := footnotesJSON(req)
	if err != nil {
		return DetailResponse{}, fmt.Errorf("encode footnotes: %w", err)
	}

	// INSERT LITERATURE INTO DATABASE, PUBLISHED TIME IS SET ONLY WHEN STATUS IS PUBLISHED
	p := saveParams(req, footnotes, publish.At(nil, req.Status))
	row, err := s.q.CreateLiterature(ctx, db.CreateLiteratureParams{
		Slug:           p.Slug,
		TitleJa:        p.TitleJa,
		TitleID:        p.TitleID,
		OriginalAuthor: p.OriginalAuthor,
		Year:           p.Year,
		AozoraUrl:      p.AozoraUrl,
		CoverUrl:       p.CoverUrl,
		Body:           p.Body,
		Footnotes:      p.Footnotes,
		Status:         p.Status,
		PublishedAt:    p.PublishedAt,
	})
	// TREAT UNIQUE VIOLATION AS SLUG TAKEN
	err = dbx.Saved("create literature", err, nil, ErrSlugTaken)
	if err != nil {
		return DetailResponse{}, err
	}
	// A NEW LITERATURE HAS NO TAGS YET
	return toDetail(row, []tag.Response{}), nil
}

// Update REPLACES EVERY COLUMN OF A LITERATURE, OPTIONAL COLUMNS NOT SENT BECOME NULL
func (s *Service) Update(ctx context.Context, id int64, req SaveRequest) (DetailResponse, error) {
	// GET CURRENT LITERATURE, IT DECIDES THE SLUG LOCK AND THE PUBLISHED TIME
	current, err := s.q.GetLiteratureByID(ctx, id)
	err = dbx.Found("get literature for update", err, ErrNotFound)
	if err != nil {
		return DetailResponse{}, err
	}

	// LOCK THE SLUG ONCE THE LITERATURE HAS BEEN PUBLISHED, BECAUSE PUBLIC LINKS USE IT
	if publish.SlugLocked(current.PublishedAt, current.Slug, req.Slug) {
		return DetailResponse{}, ErrSlugLocked
	}
	// FOOTNOTES ARE STORED AS A JSON LIST
	footnotes, err := footnotesJSON(req)
	if err != nil {
		return DetailResponse{}, fmt.Errorf("encode footnotes: %w", err)
	}

	// REPLACE COLUMNS, THE LITERATURE CAN BE DELETED BETWEEN THE GET AND THE UPDATE
	params := saveParams(req, footnotes, publish.At(current.PublishedAt, req.Status))
	params.ID = id
	row, err := s.q.UpdateLiterature(ctx, params)
	err = dbx.Saved("update literature", err, ErrNotFound, ErrSlugTaken)
	if err != nil {
		return DetailResponse{}, err
	}
	return s.detail(ctx, row)
}

// detail ADDS THE TAGS THE LITERATURE HAS TO ITS ROW
func (s *Service) detail(ctx context.Context, row db.Literature) (DetailResponse, error) {
	tags, err := s.Tags.Current(ctx, row.ID)
	if err != nil {
		return DetailResponse{}, err
	}
	return toDetail(row, tags), nil
}

// Delete REMOVES A LITERATURE THAT IS NOT PUBLISHED, PUBLIC LINKS USE THE SLUG, SO A PUBLISHED ONE MUST BE UNPUBLISHED FIRST
func (s *Service) Delete(ctx context.Context, id int64) error {
	return publish.DeleteDraft(ctx, id, "literature", s.q.DeleteDraftLiterature, s.q.GetLiteratureByID, ErrNotFound, ErrPublished)
}

// publishedCursor POINTS TO THE LAST LITERATURE OF A PUBLIC PAGE
func publishedCursor(r Response) httpx.Cursor {
	return httpx.Cursor{PublishedAt: r.PublishedAt, ID: r.ID}
}

// idCursor POINTS TO THE LAST LITERATURE OF AN ADMIN PAGE
func idCursor(r Response) httpx.Cursor {
	return httpx.Cursor{ID: r.ID}
}

// toAdminResponse MAPS AN ADMIN ROW, IT HAS THE SAME COLUMNS AS A PUBLIC ROW
func toAdminResponse(row db.ListAdminLiteratureRow) Response {
	return toResponse(db.ListPublishedLiteratureRow(row))
}

// saveParams MAPS THE REQUEST INTO THE COLUMNS THAT CREATE AND UPDATE SHARE, ID IS SET BY THE CALLER THAT NEEDS IT
func saveParams(req SaveRequest, footnotes []byte, publishedAt *time.Time) db.UpdateLiteratureParams {
	return db.UpdateLiteratureParams{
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
	}
}

// footnotesJSON ENCODES THE SENT FOOTNOTES, AN EMPTY LIST BECOMES []
func footnotesJSON(req SaveRequest) ([]byte, error) {
	if len(req.Footnotes) == 0 {
		return []byte(emptyFootnotes), nil
	}
	return json.Marshal(req.Footnotes)
}

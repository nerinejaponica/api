package song

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
)

var (
	ErrSlugTaken  = errors.New(constant.MsgSlugTaken)
	ErrSlugLocked = errors.New(constant.MsgSlugLocked)
	ErrNotFound   = errors.New(constant.MsgSongNotFound)
	ErrPublished  = errors.New(constant.MsgSongPublished)
)

type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

func (s *Service) ListPublished(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// BUILD QUERY PARAMS, FETCH ONE EXTRA ROW TO KNOW IF ANOTHER PAGE EXISTS
	params := db.ListPublishedSongsParams{PageSize: int32(page.Limit + 1)}
	if page.Cursor != nil {
		params.CursorPublishedAt = page.Cursor.PublishedAt
		params.CursorID = pgtype.Int8{Int64: page.Cursor.ID, Valid: true}
	}

	// GET PUBLISHED SONGS FROM DATABASE
	rows, err := s.q.ListPublishedSongs(ctx, params)
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list published songs: %w", err)
	}
	// MAP ROWS INTO RESPONSES
	items := make([]Response, 0, len(rows))
	for _, row := range rows {
		items = append(items, toResponse(db.ListAdminSongsRow(row)))
	}
	// CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR
	return httpx.NewListResponse(items, page.Limit, func(r Response) httpx.Cursor {
		return httpx.Cursor{PublishedAt: r.PublishedAt, ID: r.ID}
	}), nil
}

func (s *Service) GetPublishedBySlug(ctx context.Context, slug string) (DetailResponse, error) {
	// GET PUBLISHED SONG FROM DATABASE
	row, err := s.q.GetPublishedSongBySlug(ctx, slug)
	// TREAT NO ROWS AS NOT FOUND
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailResponse{}, ErrNotFound
	}
	if err != nil {
		return DetailResponse{}, fmt.Errorf("get song by slug: %w", err)
	}
	return toDetail(row), nil
}

func (s *Service) ListAdmin(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// BUILD QUERY PARAMS, FETCH ONE EXTRA ROW TO KNOW IF ANOTHER PAGE EXISTS
	params := db.ListAdminSongsParams{PageSize: int32(page.Limit + 1)}
	if page.Cursor != nil {
		params.CursorID = pgtype.Int8{Int64: page.Cursor.ID, Valid: true}
	}

	// GET SONGS OF ALL STATUSES FROM DATABASE
	rows, err := s.q.ListAdminSongs(ctx, params)
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list admin songs: %w", err)
	}
	// MAP ROWS INTO RESPONSES
	items := make([]Response, 0, len(rows))
	for _, row := range rows {
		items = append(items, toResponse(row))
	}
	// CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR FROM ID ONLY
	return httpx.NewListResponse(items, page.Limit, func(r Response) httpx.Cursor {
		return httpx.Cursor{ID: r.ID}
	}), nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (DetailResponse, error) {
	// GET SONG OF ANY STATUS FROM DATABASE
	row, err := s.q.GetSongByID(ctx, id)
	// TREAT NO ROWS AS NOT FOUND
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailResponse{}, ErrNotFound
	}
	if err != nil {
		return DetailResponse{}, fmt.Errorf("get song by id: %w", err)
	}
	return toDetail(row), nil
}

// Create SAVES A NEW SONG WITH EMPTY LYRICS AND FOOTNOTES, THEY ARE FILLED LATER BY UpdateLyrics
func (s *Service) Create(ctx context.Context, req SaveRequest) (MetadataResponse, error) {
	// SET PUBLISHED TIME ONLY WHEN STATUS IS PUBLISHED
	var publishedAt *time.Time
	if req.Status == StatusPublished {
		now := time.Now().UTC()
		publishedAt = &now
	}

	// INSERT SONG INTO DATABASE
	row, err := s.q.CreateSong(ctx, db.CreateSongParams{
		Slug:        req.Slug,
		TitleJa:     req.TitleJA,
		TitleRomaji: pgText(req.TitleRomaji),
		TitleID:     pgText(req.TitleID),
		CoverUrl:    pgText(req.CoverURL),
		Year:        pgInt2(req.Year),
		Album:       pgText(req.Album),
		Description: pgText(req.Description),
		Lyricist:    pgText(req.Lyricist),
		Composer:    pgText(req.Composer),
		MediaLinks:  mediaLinksJSON(req),
		Lyrics:      []byte(emptyLyrics),
		Footnotes:   []byte(emptyFootnotes),
		Status:      req.Status,
		PublishedAt: publishedAt,
	})
	// TREAT UNIQUE VIOLATION AS SLUG TAKEN
	if isUniqueViolation(err) {
		return MetadataResponse{}, ErrSlugTaken
	}
	if err != nil {
		return MetadataResponse{}, fmt.Errorf("create song: %w", err)
	}
	return toMetadata(row), nil
}

// Update REPLACES THE METADATA OF A SONG, LYRICS AND FOOTNOTES OF REQUEST ARE IGNORED AND STAY AS THEY ARE IN THE DATABASE
func (s *Service) Update(ctx context.Context, id int64, req SaveRequest) (MetadataResponse, error) {
	// GET CURRENT SONG, IT DECIDES THE SLUG LOCK AND THE PUBLISHED TIME
	current, err := s.q.GetSongByID(ctx, id)
	// TREAT NO ROWS AS NOT FOUND
	if errors.Is(err, pgx.ErrNoRows) {
		return MetadataResponse{}, ErrNotFound
	}
	if err != nil {
		return MetadataResponse{}, fmt.Errorf("get song for update: %w", err)
	}

	// LOCK THE SLUG ONCE THE SONG HAS BEEN PUBLISHED, BECAUSE PUBLIC LINKS USE IT
	if current.PublishedAt != nil && req.Slug != current.Slug {
		return MetadataResponse{}, ErrSlugLocked
	}

	// SET PUBLISHED TIME ONLY ON FIRST PUBLISH, UNPUBLISH AND RE-PUBLISH KEEP THE FIRST TIME
	publishedAt := current.PublishedAt
	if publishedAt == nil && req.Status == StatusPublished {
		now := time.Now().UTC()
		publishedAt = &now
	}

	// REPLACE METADATA COLUMNS, OPTIONAL COLUMNS NOT SENT BECOME NULL
	row, err := s.q.UpdateSong(ctx, db.UpdateSongParams{
		ID:          id,
		Slug:        req.Slug,
		TitleJa:     req.TitleJA,
		TitleRomaji: pgText(req.TitleRomaji),
		TitleID:     pgText(req.TitleID),
		CoverUrl:    pgText(req.CoverURL),
		Year:        pgInt2(req.Year),
		Album:       pgText(req.Album),
		Description: pgText(req.Description),
		Lyricist:    pgText(req.Lyricist),
		Composer:    pgText(req.Composer),
		MediaLinks:  mediaLinksJSON(req),
		Status:      req.Status,
		PublishedAt: publishedAt,
	})
	// TREAT NO ROWS AS NOT FOUND, THE SONG CAN BE DELETED BETWEEN THE GET AND THE UPDATE
	if errors.Is(err, pgx.ErrNoRows) {
		return MetadataResponse{}, ErrNotFound
	}
	// TREAT UNIQUE VIOLATION AS SLUG TAKEN
	if isUniqueViolation(err) {
		return MetadataResponse{}, ErrSlugTaken
	}
	if err != nil {
		return MetadataResponse{}, fmt.Errorf("update song: %w", err)
	}
	return toMetadata(row), nil
}

// UpdateLyrics REPLACES THE LYRICS AND FOOTNOTES OF A SONG, STATUS AND SLUG STAY AS THEY ARE
func (s *Service) UpdateLyrics(ctx context.Context, id int64, req LyricsRequest) (LyricsResponse, error) {
	// ENCODE LYRICS AND FOOTNOTES, DEFAULTS COME FROM GO AND NEVER FROM THE DATABASE
	lyricsJSON, err := json.Marshal(req.Document())
	if err != nil {
		return LyricsResponse{}, fmt.Errorf("encode lyrics: %w", err)
	}
	footnotesJSON, err := json.Marshal(req.FootnoteList())
	if err != nil {
		return LyricsResponse{}, fmt.Errorf("encode footnotes: %w", err)
	}

	// REPLACE LYRICS AND FOOTNOTES IN ONE STATEMENT, NO READ BEFORE BECAUSE NO RULE DEPENDS ON THE CURRENT SONG
	row, err := s.q.UpdateSongLyrics(ctx, db.UpdateSongLyricsParams{
		ID:        id,
		Lyrics:    lyricsJSON,
		Footnotes: footnotesJSON,
	})
	// TREAT NO ROWS AS NOT FOUND
	if errors.Is(err, pgx.ErrNoRows) {
		return LyricsResponse{}, ErrNotFound
	}
	if err != nil {
		return LyricsResponse{}, fmt.Errorf("update song lyrics: %w", err)
	}
	return toLyricsResponse(row), nil
}

// Delete REMOVES A SONG THAT IS NOT PUBLISHED, PUBLIC LINKS USE THE SLUG, SO A PUBLISHED SONG MUST BE UNPUBLISHED FIRST
func (s *Service) Delete(ctx context.Context, id int64) error {
	// DELETE IN ONE STATEMENT, THE STATUS CHECK IS PART OF IT SO A SONG PUBLISHED IN BETWEEN IS NEVER DELETED
	deleted, err := s.q.DeleteDraftSong(ctx, id)
	if err != nil {
		return fmt.Errorf("delete song: %w", err)
	}
	if deleted > 0 {
		return nil
	}

	// NOTHING WAS DELETED, FIND OUT WHETHER THE SONG IS MISSING OR PUBLISHED
	_, err = s.q.GetSongByID(ctx, id)
	// TREAT NO ROWS AS NOT FOUND
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("get song after delete: %w", err)
	}
	return ErrPublished
}

// mediaLinksJSON RETURNS THE SENT MEDIA LINKS, OR AN EMPTY OBJECT WHEN NOT SENT
func mediaLinksJSON(req SaveRequest) []byte {
	if len(req.MediaLinks) > 0 {
		return req.MediaLinks
	}
	return []byte(emptyMediaLinks)
}

func pgText(s *string) pgtype.Text {
	// NIL BECOMES SQL NULL
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func pgInt2(n *int16) pgtype.Int2 {
	// NIL BECOMES SQL NULL
	if n == nil {
		return pgtype.Int2{}
	}
	return pgtype.Int2{Int16: *n, Valid: true}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation
}

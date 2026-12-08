package song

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
	// GET PUBLISHED SONGS FROM DATABASE
	size, publishedAt, id := dbx.Keyset(page)
	rows, err := s.q.ListPublishedSongs(ctx, db.ListPublishedSongsParams{PageSize: size, CursorPublishedAt: publishedAt, CursorID: id})
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list published songs: %w", err)
	}
	// MAP ROWS INTO RESPONSES, CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR
	return httpx.MapPage(rows, page.Limit, toPublishedResponse, publishedCursor), nil
}

func (s *Service) GetPublishedBySlug(ctx context.Context, slug string) (DetailResponse, error) {
	// GET PUBLISHED SONG FROM DATABASE
	row, err := s.q.GetPublishedSongBySlug(ctx, slug)
	err = dbx.Found("get song by slug", err, ErrNotFound)
	if err != nil {
		return DetailResponse{}, err
	}
	return toDetail(row), nil
}

func (s *Service) ListAdmin(ctx context.Context, page httpx.Page) (httpx.ListResponse[Response], error) {
	// GET SONGS OF ALL STATUSES FROM DATABASE, THE CURSOR HOLDS THE ID ONLY
	size, _, id := dbx.Keyset(page)
	rows, err := s.q.ListAdminSongs(ctx, db.ListAdminSongsParams{PageSize: size, CursorID: id})
	if err != nil {
		return httpx.ListResponse[Response]{}, fmt.Errorf("list admin songs: %w", err)
	}
	// MAP ROWS INTO RESPONSES, CUT THE EXTRA ROW AND BUILD THE NEXT CURSOR
	return httpx.MapPage(rows, page.Limit, toResponse, idCursor), nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (DetailResponse, error) {
	// GET SONG OF ANY STATUS FROM DATABASE
	row, err := s.q.GetSongByID(ctx, id)
	err = dbx.Found("get song by id", err, ErrNotFound)
	if err != nil {
		return DetailResponse{}, err
	}
	return toDetail(row), nil
}

// Create SAVES A NEW SONG WITH EMPTY LYRICS AND FOOTNOTES, THEY ARE FILLED LATER BY UpdateLyrics
func (s *Service) Create(ctx context.Context, req SaveRequest) (MetadataResponse, error) {
	// INSERT SONG INTO DATABASE, PUBLISHED TIME IS SET ONLY WHEN STATUS IS PUBLISHED, LYRICS AND FOOTNOTES START EMPTY
	p := metadataParams(req, publish.At(nil, req.Status))
	row, err := s.q.CreateSong(ctx, db.CreateSongParams{
		Slug:        p.Slug,
		TitleJa:     p.TitleJa,
		TitleRomaji: p.TitleRomaji,
		TitleID:     p.TitleID,
		CoverUrl:    p.CoverUrl,
		Year:        p.Year,
		Album:       p.Album,
		Description: p.Description,
		Lyricist:    p.Lyricist,
		Composer:    p.Composer,
		MediaLinks:  p.MediaLinks,
		Lyrics:      []byte(emptyLyrics),
		Footnotes:   []byte(emptyFootnotes),
		Status:      p.Status,
		PublishedAt: p.PublishedAt,
	})
	// TREAT UNIQUE VIOLATION AS SLUG TAKEN
	err = dbx.Saved("create song", err, nil, ErrSlugTaken)
	if err != nil {
		return MetadataResponse{}, err
	}
	return toMetadata(row), nil
}

// Update REPLACES THE METADATA OF A SONG, LYRICS AND FOOTNOTES OF REQUEST ARE IGNORED AND STAY AS THEY ARE IN THE DATABASE
func (s *Service) Update(ctx context.Context, id int64, req SaveRequest) (MetadataResponse, error) {
	// GET CURRENT SONG, IT DECIDES THE SLUG LOCK AND THE PUBLISHED TIME
	current, err := s.q.GetSongByID(ctx, id)
	err = dbx.Found("get song for update", err, ErrNotFound)
	if err != nil {
		return MetadataResponse{}, err
	}

	// LOCK THE SLUG ONCE THE SONG HAS BEEN PUBLISHED, BECAUSE PUBLIC LINKS USE IT
	if publish.SlugLocked(current.PublishedAt, current.Slug, req.Slug) {
		return MetadataResponse{}, ErrSlugLocked
	}

	// REPLACE METADATA COLUMNS, OPTIONAL COLUMNS NOT SENT BECOME NULL, THE SONG CAN BE DELETED BETWEEN THE GET AND THE UPDATE
	params := metadataParams(req, publish.At(current.PublishedAt, req.Status))
	params.ID = id
	row, err := s.q.UpdateSong(ctx, params)
	err = dbx.Saved("update song", err, ErrNotFound, ErrSlugTaken)
	if err != nil {
		return MetadataResponse{}, err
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
	err = dbx.Found("update song lyrics", err, ErrNotFound)
	if err != nil {
		return LyricsResponse{}, err
	}
	return toLyricsResponse(row), nil
}

// Delete REMOVES A SONG THAT IS NOT PUBLISHED, PUBLIC LINKS USE THE SLUG, SO A PUBLISHED SONG MUST BE UNPUBLISHED FIRST
func (s *Service) Delete(ctx context.Context, id int64) error {
	return publish.DeleteDraft(ctx, id, "song", s.q.DeleteDraftSong, s.q.GetSongByID, ErrNotFound, ErrPublished)
}

// publishedCursor POINTS TO THE LAST SONG OF A PUBLIC PAGE
func publishedCursor(r Response) httpx.Cursor {
	return httpx.Cursor{PublishedAt: r.PublishedAt, ID: r.ID}
}

// idCursor POINTS TO THE LAST SONG OF AN ADMIN PAGE
func idCursor(r Response) httpx.Cursor {
	return httpx.Cursor{ID: r.ID}
}

// toPublishedResponse MAPS A PUBLIC ROW, IT HAS THE SAME COLUMNS AS AN ADMIN ROW
func toPublishedResponse(row db.ListPublishedSongsRow) Response {
	return toResponse(db.ListAdminSongsRow(row))
}

// mediaLinksJSON RETURNS THE SENT MEDIA LINKS, OR AN EMPTY OBJECT WHEN NOT SENT
func mediaLinksJSON(req SaveRequest) []byte {
	if len(req.MediaLinks) > 0 {
		return req.MediaLinks
	}
	return []byte(emptyMediaLinks)
}

// metadataParams MAPS THE REQUEST INTO THE COLUMNS THAT CREATE AND UPDATE SHARE, ID IS SET BY THE CALLER THAT NEEDS IT
func metadataParams(req SaveRequest, publishedAt *time.Time) db.UpdateSongParams {
	return db.UpdateSongParams{
		Slug:        req.Slug,
		TitleJa:     req.TitleJA,
		TitleRomaji: dbx.Text(req.TitleRomaji),
		TitleID:     dbx.Text(req.TitleID),
		CoverUrl:    dbx.Text(req.CoverURL),
		Year:        dbx.Int2(req.Year),
		Album:       dbx.Text(req.Album),
		Description: dbx.Text(req.Description),
		Lyricist:    dbx.Text(req.Lyricist),
		Composer:    dbx.Text(req.Composer),
		MediaLinks:  mediaLinksJSON(req),
		Status:      req.Status,
		PublishedAt: publishedAt,
	}
}

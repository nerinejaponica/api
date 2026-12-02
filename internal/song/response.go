package song

import (
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/lyrics"
)

type Response struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	TitleJA     string     `json:"title_ja"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
}

// DetailResponse IS THE FULL SONG FOR THE PUBLIC DETAIL PAGE
type DetailResponse struct {
	ID          int64           `json:"id"`
	Slug        string          `json:"slug"`
	TitleJA     string          `json:"title_ja"`
	TitleRomaji *string         `json:"title_romaji"`
	TitleID     *string         `json:"title_id"`
	CoverURL    *string         `json:"cover_url"`
	Year        *int16          `json:"year"`
	Album       *string         `json:"album"`
	Description *string         `json:"description"`
	Lyricist    *string         `json:"lyricist"`
	Composer    *string         `json:"composer"`
	MediaLinks  json.RawMessage `json:"media_links"`
	Lyrics      json.RawMessage `json:"lyrics"`
	Footnotes   json.RawMessage `json:"footnotes"`
	Status      string          `json:"status"`
	PublishedAt *time.Time      `json:"published_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// MetadataResponse IS A SONG WITHOUT LYRICS AND FOOTNOTES, RETURNED BY THE ENDPOINT THAT ONLY CHANGES SONG INFORMATION
type MetadataResponse struct {
	ID          int64           `json:"id"`
	Slug        string          `json:"slug"`
	TitleJA     string          `json:"title_ja"`
	TitleRomaji *string         `json:"title_romaji"`
	TitleID     *string         `json:"title_id"`
	CoverURL    *string         `json:"cover_url"`
	Year        *int16          `json:"year"`
	Album       *string         `json:"album"`
	Description *string         `json:"description"`
	Lyricist    *string         `json:"lyricist"`
	Composer    *string         `json:"composer"`
	MediaLinks  json.RawMessage `json:"media_links"`
	Status      string          `json:"status"`
	PublishedAt *time.Time      `json:"published_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// LyricsResponse IS THE LYRICS OF A SONG PLUS WARNINGS, WHICH DO NOT BLOCK SAVING
type LyricsResponse struct {
	ID        int64           `json:"id"`
	Lyrics    json.RawMessage `json:"lyrics"`
	Footnotes json.RawMessage `json:"footnotes"`
	UpdatedAt time.Time       `json:"updated_at"`
	Warnings  []lyrics.Issue  `json:"warnings"`
}

// MAP DATABASE MODEL INTO API RESPONSE
func toResponse(s db.ListAdminSongsRow) Response {
	return Response{
		ID:          s.ID,
		Slug:        s.Slug,
		TitleJA:     s.TitleJa,
		Status:      s.Status,
		PublishedAt: s.PublishedAt,
	}
}

// MAP FULL DATABASE MODEL INTO DETAIL RESPONSE
func toDetail(s db.Song) DetailResponse {
	return DetailResponse{
		ID:          s.ID,
		Slug:        s.Slug,
		TitleJA:     s.TitleJa,
		TitleRomaji: textPtr(s.TitleRomaji),
		TitleID:     textPtr(s.TitleID),
		CoverURL:    textPtr(s.CoverUrl),
		Year:        yearPtr(s.Year),
		Album:       textPtr(s.Album),
		Description: textPtr(s.Description),
		Lyricist:    textPtr(s.Lyricist),
		Composer:    textPtr(s.Composer),
		MediaLinks:  s.MediaLinks,
		Lyrics:      s.Lyrics,
		Footnotes:   s.Footnotes,
		Status:      s.Status,
		PublishedAt: s.PublishedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

// MAP FULL DATABASE MODEL INTO LYRICS RESPONSE, WARNINGS ARE ADDED BY THE CALLER AND NEVER null
func toLyricsResponse(s db.Song) LyricsResponse {
	return LyricsResponse{
		ID:        s.ID,
		Lyrics:    s.Lyrics,
		Footnotes: s.Footnotes,
		UpdatedAt: s.UpdatedAt,
		Warnings:  []lyrics.Issue{},
	}
}

// WithWarnings SETS THE WARNINGS OF THE RESPONSE, NEVER null
func (r LyricsResponse) WithWarnings(warnings []lyrics.Issue) LyricsResponse {
	if warnings != nil {
		r.Warnings = warnings
	}
	return r
}

// MAP FULL DATABASE MODEL INTO METADATA RESPONSE
func toMetadata(s db.Song) MetadataResponse {
	return MetadataResponse{
		ID:          s.ID,
		Slug:        s.Slug,
		TitleJA:     s.TitleJa,
		TitleRomaji: textPtr(s.TitleRomaji),
		TitleID:     textPtr(s.TitleID),
		CoverURL:    textPtr(s.CoverUrl),
		Year:        yearPtr(s.Year),
		Album:       textPtr(s.Album),
		Description: textPtr(s.Description),
		Lyricist:    textPtr(s.Lyricist),
		Composer:    textPtr(s.Composer),
		MediaLinks:  s.MediaLinks,
		Status:      s.Status,
		PublishedAt: s.PublishedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

func textPtr(t pgtype.Text) *string {
	// NULL COLUMN BECOMES JSON null
	if !t.Valid {
		return nil
	}
	return &t.String
}

func yearPtr(y pgtype.Int2) *int16 {
	// NULL COLUMN BECOMES JSON null
	if !y.Valid {
		return nil
	}
	return &y.Int16
}

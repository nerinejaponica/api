package song

import (
	"encoding/json"
	"time"

	"github.com/nerinejaponica/api/internal/artist"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/lyrics"
	"github.com/nerinejaponica/api/internal/source"
	"github.com/nerinejaponica/api/internal/tag"
)

type Response struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	TitleJA     string     `json:"title_ja"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
}

// DetailResponse IS THE FULL SONG FOR THE DETAIL PAGE, IT IS THE METADATA PLUS ITS ARTISTS, SOURCES AND TAGS, LYRICS AND FOOTNOTES
type DetailResponse struct {
	MetadataResponse
	RelationsResponse
	Lyrics    json.RawMessage `json:"lyrics"`
	Footnotes json.RawMessage `json:"footnotes"`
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

// RelationsResponse IS THE ARTISTS, SOURCES AND TAGS A SONG HAS, EACH LIST IS [] WHEN EMPTY
type RelationsResponse struct {
	Artists []artist.Response `json:"artists"`
	Sources []source.Response `json:"sources"`
	Tags    []tag.Response    `json:"tags"`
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
func toDetail(s db.Song, relations RelationsResponse) DetailResponse {
	return DetailResponse{
		MetadataResponse:  toMetadata(s),
		RelationsResponse: relations,
		Lyrics:            s.Lyrics,
		Footnotes:         s.Footnotes,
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
		TitleRomaji: dbx.TextPtr(s.TitleRomaji),
		TitleID:     dbx.TextPtr(s.TitleID),
		CoverURL:    dbx.TextPtr(s.CoverUrl),
		Year:        dbx.Int2Ptr(s.Year),
		Album:       dbx.TextPtr(s.Album),
		Description: dbx.TextPtr(s.Description),
		Lyricist:    dbx.TextPtr(s.Lyricist),
		Composer:    dbx.TextPtr(s.Composer),
		MediaLinks:  s.MediaLinks,
		Status:      s.Status,
		PublishedAt: s.PublishedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

package literature

import (
	"encoding/json"
	"time"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/tag"
)

// Response IS ONE LITERATURE IN A LIST, WITHOUT BODY AND FOOTNOTES
type Response struct {
	ID             int64      `json:"id"`
	Slug           string     `json:"slug"`
	TitleJA        string     `json:"title_ja"`
	TitleID        *string    `json:"title_id"`
	OriginalAuthor *string    `json:"original_author"`
	Year           *int16     `json:"year"`
	CoverURL       *string    `json:"cover_url"`
	Status         string     `json:"status"`
	PublishedAt    *time.Time `json:"published_at"`
}

// DetailResponse IS THE FULL LITERATURE FOR THE PUBLIC DETAIL PAGE
type DetailResponse struct {
	ID             int64           `json:"id"`
	Slug           string          `json:"slug"`
	TitleJA        string          `json:"title_ja"`
	TitleID        *string         `json:"title_id"`
	OriginalAuthor *string         `json:"original_author"`
	Year           *int16          `json:"year"`
	AozoraURL      *string         `json:"aozora_url"`
	CoverURL       *string         `json:"cover_url"`
	Body           string          `json:"body"`
	Footnotes      json.RawMessage `json:"footnotes"`
	Status         string          `json:"status"`
	PublishedAt    *time.Time      `json:"published_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	Tags           []tag.Response  `json:"tags"`
}

// MAP LIST ROW INTO API RESPONSE
func toResponse(l db.ListPublishedLiteratureRow) Response {
	return Response{
		ID:             l.ID,
		Slug:           l.Slug,
		TitleJA:        l.TitleJa,
		TitleID:        dbx.TextPtr(l.TitleID),
		OriginalAuthor: dbx.TextPtr(l.OriginalAuthor),
		Year:           dbx.Int2Ptr(l.Year),
		CoverURL:       dbx.TextPtr(l.CoverUrl),
		Status:         l.Status,
		PublishedAt:    l.PublishedAt,
	}
}

// MAP FULL DATABASE MODEL INTO DETAIL RESPONSE
func toDetail(l db.Literature, tags []tag.Response) DetailResponse {
	return DetailResponse{
		ID:             l.ID,
		Slug:           l.Slug,
		TitleJA:        l.TitleJa,
		TitleID:        dbx.TextPtr(l.TitleID),
		OriginalAuthor: dbx.TextPtr(l.OriginalAuthor),
		Year:           dbx.Int2Ptr(l.Year),
		AozoraURL:      dbx.TextPtr(l.AozoraUrl),
		CoverURL:       dbx.TextPtr(l.CoverUrl),
		Body:           l.Body,
		Footnotes:      l.Footnotes,
		Status:         l.Status,
		PublishedAt:    l.PublishedAt,
		UpdatedAt:      l.UpdatedAt,
		Tags:           tags,
	}
}

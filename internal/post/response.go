package post

import (
	"time"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/tag"
)

// Response IS ONE POST IN A LIST, WITHOUT BODY
type Response struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Excerpt     *string    `json:"excerpt"`
	CoverURL    *string    `json:"cover_url"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
}

// DetailResponse IS THE FULL POST FOR THE PUBLIC DETAIL PAGE
type DetailResponse struct {
	ID          int64          `json:"id"`
	Slug        string         `json:"slug"`
	Title       string         `json:"title"`
	Excerpt     *string        `json:"excerpt"`
	CoverURL    *string        `json:"cover_url"`
	Body        string         `json:"body"`
	Status      string         `json:"status"`
	PublishedAt *time.Time     `json:"published_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Tags        []tag.Response `json:"tags"`
}

// MAP LIST ROW INTO API RESPONSE
func toResponse(p db.ListPublishedPostsRow) Response {
	return Response{
		ID:          p.ID,
		Slug:        p.Slug,
		Title:       p.Title,
		Excerpt:     dbx.TextPtr(p.Excerpt),
		CoverURL:    dbx.TextPtr(p.CoverUrl),
		Status:      p.Status,
		PublishedAt: p.PublishedAt,
	}
}

// MAP ADMIN LIST ROW INTO API RESPONSE, IT HAS THE SAME COLUMNS AS A PUBLIC ROW
func toAdminResponse(p db.ListAdminPostsRow) Response {
	return toResponse(db.ListPublishedPostsRow(p))
}

// MAP FULL DATABASE MODEL INTO DETAIL RESPONSE
func toDetail(p db.Post, tags []tag.Response) DetailResponse {
	return DetailResponse{
		ID:          p.ID,
		Slug:        p.Slug,
		Title:       p.Title,
		Excerpt:     dbx.TextPtr(p.Excerpt),
		CoverURL:    dbx.TextPtr(p.CoverUrl),
		Body:        p.Body,
		Status:      p.Status,
		PublishedAt: p.PublishedAt,
		UpdatedAt:   p.UpdatedAt,
		Tags:        tags,
	}
}

// Package artist HOLDS THE ARTISTS THAT SONGS CAN POINT TO
package artist

import (
	"context"
	"strings"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/taxonomy"
	"github.com/nerinejaponica/api/internal/validate"
)

// SaveRequest IS THE BODY OF CREATE AND UPDATE, THE ROMAJI IS A POINTER SO "NOT SENT" DIFFERS FROM AN EMPTY STRING
type SaveRequest struct {
	Slug       string  `json:"slug"`
	NameJa     string  `json:"name_ja"`
	NameRomaji *string `json:"name_romaji"`
}

func (req *SaveRequest) Normalize() {
	req.Slug = strings.TrimSpace(req.Slug)
	req.NameJa = strings.TrimSpace(req.NameJa)
	req.NameRomaji = validate.TrimmedOrNil(req.NameRomaji)
}

func (req SaveRequest) Validate() map[string]string {
	errs := map[string]string{}
	validate.Slug(errs, req.Slug)
	validate.RequiredText(errs, "name_ja", req.NameJa, taxonomy.NameMaxLen)
	validate.CheckLen(errs, "name_romaji", req.NameRomaji, taxonomy.NameMaxLen)
	return errs
}

// Response IS ONE ARTIST
type Response struct {
	ID         int64   `json:"id"`
	Slug       string  `json:"slug"`
	NameJa     string  `json:"name_ja"`
	NameRomaji *string `json:"name_romaji"`
}

// ToResponse MAPS A ROW INTO ITS RESPONSE, SONGS SHOW IT NEXT TO THEIR OWN DATA
func ToResponse(a db.Artist) Response {
	return Response{ID: a.ID, Slug: a.Slug, NameJa: a.NameJa, NameRomaji: dbx.TextPtr(a.NameRomaji)}
}

// Handler SERVES THE LIST OF ARTISTS AND THE ADMIN ENDPOINTS
type Handler = httpx.Catalog[SaveRequest, *SaveRequest, Response]

func NewHandler(q db.Querier) Handler {
	return taxonomy.Store[db.Artist, SaveRequest, *SaveRequest, Response]{
		Name:   "artist",
		Labels: constant.ArtistLabels,
		Slug:   func(req SaveRequest) string { return req.Slug },
		List:   q.ListArtists,
		Create: func(ctx context.Context, req SaveRequest) (db.Artist, error) {
			return q.CreateArtist(ctx, db.CreateArtistParams{Slug: req.Slug, NameJa: req.NameJa, NameRomaji: dbx.Text(req.NameRomaji)})
		},
		Update: func(ctx context.Context, id int64, req SaveRequest) (db.Artist, error) {
			return q.UpdateArtist(ctx, db.UpdateArtistParams{ID: id, Slug: req.Slug, NameJa: req.NameJa, NameRomaji: dbx.Text(req.NameRomaji)})
		},
		Delete: q.DeleteArtist,
		Map:    ToResponse,
	}.Catalog()
}

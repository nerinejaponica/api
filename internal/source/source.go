// Package source HOLDS THE SOURCES (ANIME, GAME, ALBUM) THAT SONGS CAN POINT TO
package source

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
	Kind       string  `json:"kind"`
}

// DefaultKind MAKES A NEW SOURCE OF KIND lainnya WHEN NO KIND IS SENT, AN UPDATE NEVER CALLS IT
func (req *SaveRequest) DefaultKind() {
	if req.Kind == "" {
		req.Kind = constant.KindOther
	}
}

func (req *SaveRequest) Normalize() {
	req.Slug = strings.TrimSpace(req.Slug)
	req.NameJa = strings.TrimSpace(req.NameJa)
	req.Kind = strings.TrimSpace(req.Kind)
	req.NameRomaji = validate.TrimmedOrNil(req.NameRomaji)
}

func (req SaveRequest) Validate() map[string]string {
	errs := map[string]string{}
	validate.Slug(errs, req.Slug)
	validate.RequiredText(errs, "name_ja", req.NameJa, taxonomy.NameMaxLen)
	validate.CheckLen(errs, "name_romaji", req.NameRomaji, taxonomy.NameMaxLen)
	validateKind(errs, req.Kind)
	return errs
}

// validateKind ADDS AN ERROR FOR THE kind FIELD WHEN IT IS NOT ONE OF THE KINDS
func validateKind(errs map[string]string, kind string) {
	switch kind {
	case constant.KindAnime, constant.KindGame, constant.KindAlbum, constant.KindOther:
		return
	}
	errs["kind"] = constant.MsgSourceKindInvalid
}

// Response IS ONE SOURCE
type Response struct {
	ID         int64   `json:"id"`
	Slug       string  `json:"slug"`
	NameJa     string  `json:"name_ja"`
	NameRomaji *string `json:"name_romaji"`
	Kind       string  `json:"kind"`
}

// ToResponse MAPS A ROW INTO ITS RESPONSE, SONGS SHOW IT NEXT TO THEIR OWN DATA
func ToResponse(s db.Source) Response {
	return Response{ID: s.ID, Slug: s.Slug, NameJa: s.NameJa, NameRomaji: dbx.TextPtr(s.NameRomaji), Kind: s.Kind}
}

// Handler SERVES THE LIST OF SOURCES AND THE ADMIN ENDPOINTS
type Handler = httpx.Catalog[SaveRequest, *SaveRequest, Response]

func NewHandler(q db.Querier) Handler {
	return taxonomy.Store[db.Source, SaveRequest, *SaveRequest, Response]{
		Name:    "source",
		Labels:  constant.SourceLabels,
		Slug:    func(req SaveRequest) string { return req.Slug },
		Default: (*SaveRequest).DefaultKind,
		List:    q.ListSources,
		Create: func(ctx context.Context, req SaveRequest) (db.Source, error) {
			return q.CreateSource(ctx, db.CreateSourceParams{Slug: req.Slug, NameJa: req.NameJa, NameRomaji: dbx.Text(req.NameRomaji), Kind: req.Kind})
		},
		Update: func(ctx context.Context, id int64, req SaveRequest) (db.Source, error) {
			return q.UpdateSource(ctx, db.UpdateSourceParams{ID: id, Slug: req.Slug, NameJa: req.NameJa, NameRomaji: dbx.Text(req.NameRomaji), Kind: req.Kind})
		},
		Delete: q.DeleteSource,
		Map:    ToResponse,
	}.Catalog()
}

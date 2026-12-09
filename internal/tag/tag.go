// Package tag HOLDS THE TAGS THAT SONGS AND LITERATURE CAN CARRY
package tag

import (
	"context"
	"strings"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/taxonomy"
	"github.com/nerinejaponica/api/internal/validate"
)

// SaveRequest IS THE BODY OF CREATE AND UPDATE
type SaveRequest struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (req *SaveRequest) Normalize() {
	req.Slug = strings.TrimSpace(req.Slug)
	req.Name = strings.TrimSpace(req.Name)
}

func (req SaveRequest) Validate() map[string]string {
	errs := map[string]string{}
	validate.Slug(errs, req.Slug)
	validate.RequiredText(errs, "name", req.Name, taxonomy.NameMaxLen)
	return errs
}

// Response IS ONE TAG
type Response struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// ToResponse MAPS A ROW INTO ITS RESPONSE, SONGS SHOW IT NEXT TO THEIR OWN DATA
func ToResponse(t db.Tag) Response {
	return Response{ID: t.ID, Slug: t.Slug, Name: t.Name}
}

// Handler SERVES THE LIST OF TAGS AND THE ADMIN ENDPOINTS
type Handler = httpx.Catalog[SaveRequest, *SaveRequest, Response]

func NewHandler(q db.Querier) Handler {
	return taxonomy.Store[db.Tag, SaveRequest, *SaveRequest, Response]{
		Name:   "tag",
		Labels: constant.TagLabels,
		Slug:   func(req SaveRequest) string { return req.Slug },
		List:   q.ListTags,
		Create: func(ctx context.Context, req SaveRequest) (db.Tag, error) {
			return q.CreateTag(ctx, db.CreateTagParams{Slug: req.Slug, Name: req.Name})
		},
		Update: func(ctx context.Context, id int64, req SaveRequest) (db.Tag, error) {
			return q.UpdateTag(ctx, db.UpdateTagParams{ID: id, Slug: req.Slug, Name: req.Name})
		},
		Delete: q.DeleteTag,
		Map:    ToResponse,
	}.Catalog()
}

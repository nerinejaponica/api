// Package latest HOLDS THE MIXED LIST OF THE NEWEST PUBLISHED SONGS, LITERATURE AND POSTS FOR THE LANDING PAGE
package latest

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
)

// Item IS ONE PUBLISHED CONTENT. Summary IS THE DESCRIPTION OF A SONG, THE ORIGINAL AUTHOR OF A LITERATURE AND THE EXCERPT OF A POST
type Item struct {
	Type        string     `json:"type"`
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Summary     *string    `json:"summary"`
	CoverURL    *string    `json:"cover_url"`
	PublishedAt *time.Time `json:"published_at"`
}

// Response IS THE LIST, THERE IS NO NEXT CURSOR BECAUSE THE LIST IS ONLY THE NEWEST PART
type Response struct {
	Data []Item `json:"data"`
}

// Query IS THE INPUT OF THE ENDPOINT
type Query struct {
	Type  string
	Limit int
}

// ParseQuery READS ?type= AND ?limit=, IT RETURNS ERRORS PER FIELD, EMPTY WHEN THE INPUT IS VALID
func ParseQuery(r *http.Request) (Query, map[string]string) {
	values := r.URL.Query()
	query := Query{Type: typeAll, Limit: defaultLimit}
	errs := map[string]string{}

	// A MISSING TYPE MEANS ALL
	if raw := values.Get("type"); raw != "" {
		switch raw {
		case typeAll, typeSong, typeLiterature, typePost:
			query.Type = raw
		default:
			errs["type"] = constant.MsgLatestTypeInvalid
		}
	}
	// A MISSING LIMIT MEANS THE DEFAULT
	if raw := values.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > maxLimit {
			errs["limit"] = fmt.Sprintf(constant.MsgLimitInvalidFmt, maxLimit)
		} else {
			query.Limit = limit
		}
	}
	return query, errs
}

// Service READS THE LIST
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) Service {
	return Service{q: q}
}

// List READS THE NEWEST PUBLISHED CONTENT OF THE TYPE, THE LIST IS [] WHEN THERE IS NONE
func (s Service) List(ctx context.Context, query Query) (Response, error) {
	rows, err := s.q.ListLatest(ctx, db.ListLatestParams{Kind: query.Type, PageSize: int32(query.Limit)})
	if err != nil {
		return Response{}, fmt.Errorf("list latest: %w", err)
	}
	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, Item{
			Type:        row.Type,
			ID:          row.ID,
			Slug:        row.Slug,
			Title:       row.Title,
			Summary:     dbx.TextPtr(row.Summary),
			CoverURL:    dbx.TextPtr(row.CoverUrl),
			PublishedAt: row.PublishedAt,
		})
	}
	return Response{Data: items}, nil
}

// Handler SERVES THE PUBLIC LIST
type Handler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return Handler{service: service}
}

func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.get)
	return r
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	query, errs := ParseQuery(r)
	if len(errs) > 0 {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, errs)
		return
	}
	res, err := h.service.List(r.Context(), query)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

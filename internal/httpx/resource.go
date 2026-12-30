package httpx

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/validate"
)

// NotFound ANSWERS 404 WHEN err MATCHES, message TELLS WHICH ROW WAS NOT FOUND
func NotFound(err error, message string) ErrorRule {
	return ErrorRule{Err: err, Status: http.StatusNotFound, Code: constant.CodeNotFound, Message: message}
}

// Conflict ANSWERS 409 WHEN err MATCHES
func Conflict(err error, code, message string) ErrorRule {
	return ErrorRule{Err: err, Status: http.StatusConflict, Code: code, Message: message}
}

// PublicRoutes MOUNTS THE LIST AND THE DETAIL BY SLUG OF PUBLISHED ROWS
func PublicRoutes[L, D any](
	list func(context.Context, Page) (ListResponse[L], error),
	bySlug func(context.Context, string) (D, error),
	notFound ErrorRule,
) chi.Router {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		ServeList(w, req, list)
	})
	r.Get("/{slug}", func(w http.ResponseWriter, req *http.Request) {
		item, err := bySlug(req.Context(), chi.URLParam(req, "slug"))
		if err != nil {
			WriteError(w, req, err, notFound)
			return
		}
		JSON(w, http.StatusOK, item)
	})
	return r
}

// Admin HOLDS WHAT THE ADMIN ENDPOINTS OF ONE ENTITY NEED, T IS THE BODY, L A LIST ITEM, D THE DETAIL AND M WHAT A SAVE RETURNS
type Admin[T any, P Validated[T], L, D, M any] struct {
	// INVALID IS THE MESSAGE OF A 422, DEFAULT FILLS A NEW ROW BEFORE IT IS CHECKED AND SLUG READS THE SLUG OF THE BODY
	Invalid string
	Default func(*T)
	Slug    func(T) string
	// Cover READS THE cover_url OF THE BODY, WHEN CoverBase IS SET IT MUST BE A FILE UNDER CoverBase (THE PUBLIC URL OF THE BUCKET)
	Cover     func(T) *string
	CoverBase string
	// KNOWN ERRORS, TAKEN AND LOCKED SHOW THE SLUG IN THEIR DETAILS
	NotFound  ErrorRule
	Published ErrorRule
	Taken     ErrorRule
	Locked    ErrorRule
	// SERVICE CALLS
	List   func(context.Context, Page) (ListResponse[L], error)
	Get    func(context.Context, int64) (D, error)
	Create func(context.Context, T) (M, error)
	Update func(context.Context, int64, T) (M, error)
	Delete func(context.Context, int64) error
}

// Routes MOUNTS LIST, DETAIL, CREATE, UPDATE AND DELETE
func (a Admin[T, P, L, D, M]) Routes() chi.Router {
	r := chi.NewRouter()
	r.Delete("/{id}", func(w http.ResponseWriter, req *http.Request) {
		ServeDelete(w, req, a.Delete, a.Published, a.NotFound)
	})
	r.Put("/{id}", func(w http.ResponseWriter, req *http.Request) {
		ServeUpdate[T, P](w, req, a.Invalid, a.Update, a.updateRules, a.coverCheck)
	})
	r.Get("/{id}", func(w http.ResponseWriter, req *http.Request) {
		ServeByID(w, req, a.Get, a.NotFound)
	})
	r.Post("/", func(w http.ResponseWriter, req *http.Request) {
		ServeCreate[T, P](w, req, a.Invalid, a.Default, a.Create, a.createRules, a.coverCheck)
	})
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		ServeAdminList(w, req, a.List)
	})
	return r
}

// createRules LISTS THE KNOWN ERRORS OF A CREATE
func (a Admin[T, P, L, D, M]) createRules(body T) []ErrorRule {
	return []ErrorRule{withSlug(a.Taken, a.Slug(body))}
}

// updateRules LISTS THE KNOWN ERRORS OF AN UPDATE
func (a Admin[T, P, L, D, M]) updateRules(body T) []ErrorRule {
	slug := a.Slug(body)
	return []ErrorRule{a.NotFound, withSlug(a.Locked, slug), withSlug(a.Taken, slug)}
}

// withSlug SHOWS THE SLUG IN THE DETAILS OF A RULE
func withSlug(rule ErrorRule, slug string) ErrorRule {
	rule.Details = map[string]string{"slug": slug}
	return rule
}

// coverCheck CHECKS THE cover_url OF THE BODY AGAINST CoverBase
func (a Admin[T, P, L, D, M]) coverCheck(body T) map[string]string {
	errs := map[string]string{}
	// SKIP WHEN THIS RESOURCE HAS NO cover_url
	if a.Cover != nil {
		validate.StorageURL(errs, "cover_url", a.Cover(body), a.CoverBase)
	}
	return errs
}

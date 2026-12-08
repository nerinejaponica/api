package post

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
)

var (
	notFoundRule = httpx.ErrorRule{
		Err: ErrNotFound, Status: http.StatusNotFound,
		Code: constant.CodeNotFound, Message: constant.MsgPostNotFound,
	}
	publishedRule = httpx.ErrorRule{
		Err: ErrPublished, Status: http.StatusConflict,
		Code: constant.CodePostPublished, Message: constant.MsgPostPublishedClient,
	}
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Get("/{slug}", h.detail)
	return r
}

func (h *Handler) AdminRoutes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.create)
	r.Put("/{id}", h.update)
	r.Delete("/{id}", h.delete)
	r.Get("/{id}", h.detailAdmin)
	r.Get("/", h.listAdmin)
	return r
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	// GET PUBLISHED POST BY SLUG
	item, err := h.svc.GetPublishedBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule)
		return
	}
	// SUCCESS GET POST
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	httpx.ServeList(w, r, h.svc.ListPublished)
}

func (h *Handler) listAdmin(w http.ResponseWriter, r *http.Request) {
	httpx.ServeList(w, r, h.svc.ListAdmin)
}

func (h *Handler) detailAdmin(w http.ResponseWriter, r *http.Request) {
	httpx.ServeByID(w, r, h.svc.GetByID, notFoundRule)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	// DECODE AND NORMALIZE REQUEST BODY, CREATE USES DRAFT AS DEFAULT STATUS
	req, ok := httpx.DecodeSave[SaveRequest](w, r)
	if !ok {
		return
	}
	if req.Status == "" {
		req.Status = StatusDraft
	}

	// VALIDATE REQUEST
	if httpx.Invalid(w, constant.MsgPostInvalid, req.Validate()) {
		return
	}

	// CREATE POST
	item, err := h.svc.Create(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, err, slugTakenRule(req.Slug))
		return
	}
	// SUCCESS CREATE POST
	httpx.JSON(w, http.StatusCreated, item)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	httpx.ServeUpdate[SaveRequest](w, r, constant.MsgPostInvalid, h.svc.Update, updateRules)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	httpx.ServeDelete(w, r, h.svc.Delete, publishedRule, notFoundRule)
}

// updateRules LISTS THE KNOWN ERRORS OF AN UPDATE, THE SLUG IS SHOWN IN THE CONFLICTS
func updateRules(req SaveRequest) []httpx.ErrorRule {
	return []httpx.ErrorRule{notFoundRule, slugLockedRule(req.Slug), slugTakenRule(req.Slug)}
}

// slugTakenRule ANSWERS 409 AND SHOWS THE SLUG THAT IS ALREADY USED
func slugTakenRule(slug string) httpx.ErrorRule {
	return httpx.ErrorRule{
		Err: ErrSlugTaken, Status: http.StatusConflict,
		Code: constant.CodeSlugTaken, Message: constant.MsgSlugTakenPostClient,
		Details: map[string]string{"slug": slug},
	}
}

// slugLockedRule ANSWERS 409 AND SHOWS THE SLUG THAT CANNOT CHANGE
func slugLockedRule(slug string) httpx.ErrorRule {
	return httpx.ErrorRule{
		Err: ErrSlugLocked, Status: http.StatusConflict,
		Code: constant.CodeSlugLocked, Message: constant.MsgSlugLockedPostClient,
		Details: map[string]string{"slug": slug},
	}
}

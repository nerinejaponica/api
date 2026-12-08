package literature

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
)

var (
	notFoundRule = httpx.ErrorRule{
		Err: ErrNotFound, Status: http.StatusNotFound,
		Code: constant.CodeNotFound, Message: constant.MsgLiteratureNotFound,
	}
	publishedRule = httpx.ErrorRule{
		Err: ErrPublished, Status: http.StatusConflict,
		Code: constant.CodeLiteraturePublished, Message: constant.MsgLiteraturePublishedClient,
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
	r.Get("/", h.listAdmin)
	r.Get("/{id}", h.detailAdmin)
	r.Post("/", h.create)
	r.Put("/{id}", h.update)
	r.Delete("/{id}", h.delete)
	return r
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	httpx.ServeList(w, r, h.svc.ListPublished)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	// GET PUBLISHED LITERATURE BY SLUG
	item, err := h.svc.GetPublishedBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule)
		return
	}
	// SUCCESS GET LITERATURE
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) listAdmin(w http.ResponseWriter, r *http.Request) {
	httpx.ServeList(w, r, h.svc.ListAdmin)
}

func (h *Handler) detailAdmin(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	// GET LITERATURE BY ID, ANY STATUS
	item, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule)
		return
	}
	// SUCCESS GET LITERATURE
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	// DECODE AND NORMALIZE REQUEST BODY, CREATE USES DRAFT AS DEFAULT STATUS
	req, ok := decodeSaveRequest(w, r)
	if !ok {
		return
	}
	if req.Status == "" {
		req.Status = StatusDraft
	}

	// VALIDATE REQUEST
	errs := req.Validate()
	if len(errs) > 0 {
		httpx.Error(w, http.StatusUnprocessableEntity, constant.CodeValidationFailed, constant.MsgLiteratureInvalid, errs)
		return
	}

	// CREATE LITERATURE
	item, err := h.svc.Create(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, err, slugTakenRule(req.Slug))
		return
	}
	// SUCCESS CREATE LITERATURE
	httpx.JSON(w, http.StatusCreated, item)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	// DECODE AND NORMALIZE REQUEST BODY, STATUS MUST BE SENT SO AN UPDATE NEVER UNPUBLISHES BY ACCIDENT
	req, ok := decodeSaveRequest(w, r)
	if !ok {
		return
	}

	// VALIDATE REQUEST
	errs := req.Validate()
	if len(errs) > 0 {
		httpx.Error(w, http.StatusUnprocessableEntity, constant.CodeValidationFailed, constant.MsgLiteratureInvalid, errs)
		return
	}

	// UPDATE LITERATURE
	item, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule, slugLockedRule(req.Slug), slugTakenRule(req.Slug))
		return
	}
	// SUCCESS UPDATE LITERATURE
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	// DELETE LITERATURE, A PUBLISHED ONE MUST BE UNPUBLISHED FIRST BECAUSE PUBLIC LINKS USE ITS SLUG
	err := h.svc.Delete(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err, publishedRule, notFoundRule)
		return
	}
	// SUCCESS DELETE LITERATURE, NOTHING LEFT TO RETURN
	w.WriteHeader(http.StatusNoContent)
}

// slugTakenRule ANSWERS 409 AND SHOWS THE SLUG THAT IS ALREADY USED
func slugTakenRule(slug string) httpx.ErrorRule {
	return httpx.ErrorRule{
		Err: ErrSlugTaken, Status: http.StatusConflict,
		Code: constant.CodeSlugTaken, Message: constant.MsgSlugTakenLiteratureClient,
		Details: map[string]string{"slug": slug},
	}
}

// slugLockedRule ANSWERS 409 AND SHOWS THE SLUG THAT CANNOT CHANGE
func slugLockedRule(slug string) httpx.ErrorRule {
	return httpx.ErrorRule{
		Err: ErrSlugLocked, Status: http.StatusConflict,
		Code: constant.CodeSlugLocked, Message: constant.MsgSlugLockedLiteratureClient,
		Details: map[string]string{"slug": slug},
	}
}

// decodeSaveRequest DECODES AND NORMALIZES THE BODY OF CREATE AND UPDATE, AND WRITES THE ERROR WHEN THE BODY IS NOT VALID JSON
func decodeSaveRequest(w http.ResponseWriter, r *http.Request) (SaveRequest, bool) {
	var req SaveRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidJSON, err.Error(), nil)
		return SaveRequest{}, false
	}
	req.Normalize()
	return req, true
}

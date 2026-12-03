package literature

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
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
	// PARSE LIMIT AND CURSOR
	page, errs := httpx.ParsePage(r)
	if len(errs) > 0 {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, errs)
		return
	}

	// GET PUBLISHED LITERATURE
	items, err := h.svc.ListPublished(r.Context(), page)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS GET LITERATURE
	httpx.JSON(w, http.StatusOK, items)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	// GET PUBLISHED LITERATURE BY SLUG
	item, err := h.svc.GetPublishedBySlug(r.Context(), chi.URLParam(r, "slug"))
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgLiteratureNotFound, nil)
		return
	case err != nil:
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS GET LITERATURE
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) listAdmin(w http.ResponseWriter, r *http.Request) {
	// PARSE LIMIT AND CURSOR
	page, errs := httpx.ParsePage(r)
	if len(errs) > 0 {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, errs)
		return
	}

	// GET LITERATURE OF ALL STATUSES
	items, err := h.svc.ListAdmin(r.Context(), page)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS GET LITERATURE
	httpx.JSON(w, http.StatusOK, items)
}

func (h *Handler) detailAdmin(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	// GET LITERATURE BY ID, ANY STATUS
	item, err := h.svc.GetByID(r.Context(), id)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgLiteratureNotFound, nil)
		return
	case err != nil:
		httpx.InternalError(w, r, err)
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
	switch {
	case errors.Is(err, ErrSlugTaken):
		httpx.Error(w, http.StatusConflict, constant.CodeSlugTaken, constant.MsgSlugTakenLiteratureClient, map[string]string{"slug": req.Slug})
		return
	case err != nil:
		httpx.InternalError(w, r, err)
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
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgLiteratureNotFound, nil)
		return
	case errors.Is(err, ErrSlugLocked):
		httpx.Error(w, http.StatusConflict, constant.CodeSlugLocked, constant.MsgSlugLockedLiteratureClient, map[string]string{"slug": req.Slug})
		return
	case errors.Is(err, ErrSlugTaken):
		httpx.Error(w, http.StatusConflict, constant.CodeSlugTaken, constant.MsgSlugTakenLiteratureClient, map[string]string{"slug": req.Slug})
		return
	case err != nil:
		httpx.InternalError(w, r, err)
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
	switch {
	case errors.Is(err, ErrPublished):
		httpx.Error(w, http.StatusConflict, constant.CodeLiteraturePublished, constant.MsgLiteraturePublishedClient, nil)
		return
	case err != nil && !errors.Is(err, ErrNotFound):
		httpx.InternalError(w, r, err)
		return
	case err != nil:
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgLiteratureNotFound, nil)
		return
	}
	// SUCCESS DELETE LITERATURE, NOTHING LEFT TO RETURN
	w.WriteHeader(http.StatusNoContent)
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

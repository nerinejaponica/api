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

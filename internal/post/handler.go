package post

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
)

var notFoundRule = httpx.ErrorRule{
	Err: ErrNotFound, Status: http.StatusNotFound,
	Code: constant.CodeNotFound, Message: constant.MsgPostNotFound,
}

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

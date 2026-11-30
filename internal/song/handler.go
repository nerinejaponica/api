package song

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
	r.Post("/", h.create)
	return r
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	// PARSE LIMIT AND CURSOR
	page, errs := httpx.ParsePage(r)
	if len(errs) > 0 {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, errs)
		return
	}

	// GET PUBLISHED SONGS
	songs, err := h.svc.ListPublished(r.Context(), page)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS GET SONGS
	httpx.JSON(w, http.StatusOK, songs)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	// GET PUBLISHED SONG BY SLUG
	song, err := h.svc.GetPublishedBySlug(r.Context(), chi.URLParam(r, "slug"))
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgSongNotFound, nil)
		return
	case err != nil:
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS GET SONG
	httpx.JSON(w, http.StatusOK, song)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	// DECODE REQUEST BODY
	var req CreateRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidJSON, err.Error(), nil)
		return
	}

	// NORMALIZE AND VALIDATE REQUEST
	req.Normalize()
	if errs := req.Validate(); len(errs) > 0 {
		httpx.Error(w, http.StatusUnprocessableEntity, constant.CodeValidationFailed, constant.MsgSongInvalid, errs)
		return
	}

	// CREATE SONG
	song, err := h.svc.Create(r.Context(), req)
	switch {
	case errors.Is(err, ErrSlugTaken):
		httpx.Error(w, http.StatusConflict, constant.CodeSlugTaken, constant.MsgSlugTakenClient, map[string]string{"slug": req.Slug})
		return
	case err != nil:
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS CREATE SONG
	httpx.JSON(w, http.StatusCreated, song)
}

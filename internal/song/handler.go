package song

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/lyrics"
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

func (h *Handler) listAdmin(w http.ResponseWriter, r *http.Request) {
	// PARSE LIMIT AND CURSOR
	page, errs := httpx.ParsePage(r)
	if len(errs) > 0 {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, errs)
		return
	}

	// GET SONGS OF ALL STATUSES
	songs, err := h.svc.ListAdmin(r.Context(), page)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS GET SONGS
	httpx.JSON(w, http.StatusOK, songs)
}

func (h *Handler) detailAdmin(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH, A REAL ID IS A POSITIVE WHOLE NUMBER
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, map[string]string{"id": constant.MsgIDInvalid})
		return
	}

	// GET SONG BY ID, ANY STATUS
	song, err := h.svc.GetByID(r.Context(), id)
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

	// NORMALIZE AND VALIDATE REQUEST, LYRICS ERRORS ARE REPORTED TOGETHER WITH FIELD ERRORS
	req.Normalize()
	errs := req.Validate()
	lyricsResult := req.ValidateLyrics()
	if len(errs) > 0 || !lyricsResult.OK() {
		httpx.Error(w, http.StatusUnprocessableEntity, constant.CodeValidationFailed, constant.MsgSongInvalid, validationDetails(errs, lyricsResult))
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
	// SUCCESS CREATE SONG, WARNINGS DO NOT BLOCK SAVING BUT ARE SHOWN TO THE EDITOR
	httpx.JSON(w, http.StatusCreated, NewCreateResponse(song, lyricsResult.Warnings))
}

// validationDetails MERGES FIELD ERRORS AND LYRICS ERRORS INTO ONE DETAILS OBJECT
func validationDetails(errs map[string]string, result lyrics.Result) map[string]any {
	details := make(map[string]any, len(errs)+1)
	for field, msg := range errs {
		details[field] = msg
	}
	// LYRICS ERRORS KEEP THEIR PATH SO THE EDITOR CAN POINT AT THE LINE
	if !result.OK() {
		details["lyrics"] = result.Errors
	}
	return details
}

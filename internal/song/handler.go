package song

import (
	"errors"
	"net/http"
	"strconv"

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
	r.Put("/{id}/lyrics", h.updateLyrics)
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
	// PARSE ID FROM PATH
	id, ok := parseID(w, r)
	if !ok {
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
	// DECODE AND NORMALIZE REQUEST BODY, CREATE USES DRAFT AS DEFAULT STATUS, LYRICS ARE SENT LATER TO THE LYRICS ENDPOINT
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

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := parseID(w, r)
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
		httpx.Error(w, http.StatusUnprocessableEntity, constant.CodeValidationFailed, constant.MsgSongInvalid, errs)
		return
	}

	// UPDATE SONG
	song, err := h.svc.Update(r.Context(), id, req)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgSongNotFound, nil)
		return
	case errors.Is(err, ErrSlugLocked):
		httpx.Error(w, http.StatusConflict, constant.CodeSlugLocked, constant.MsgSlugLockedClient, map[string]string{"slug": req.Slug})
		return
	case errors.Is(err, ErrSlugTaken):
		httpx.Error(w, http.StatusConflict, constant.CodeSlugTaken, constant.MsgSlugTakenClient, map[string]string{"slug": req.Slug})
		return
	case err != nil:
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS UPDATE SONG
	httpx.JSON(w, http.StatusOK, song)
}

func (h *Handler) updateLyrics(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	// DECODE REQUEST BODY, SONG INFORMATION IS NOT PART OF THIS ENDPOINT
	var req LyricsRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidJSON, err.Error(), nil)
		return
	}

	// VALIDATE LYRICS, ERRORS KEEP THEIR PATH SO THE EDITOR CAN POINT AT THE LINE
	result := req.Validate()
	if !result.OK() {
		httpx.Error(w, http.StatusUnprocessableEntity, constant.CodeValidationFailed, constant.MsgLyricsInvalid, map[string]any{"lyrics": result.Errors})
		return
	}

	// UPDATE LYRICS
	saved, err := h.svc.UpdateLyrics(r.Context(), id, req)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgSongNotFound, nil)
		return
	case err != nil:
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS UPDATE LYRICS, WARNINGS DO NOT BLOCK SAVING BUT ARE SHOWN TO THE EDITOR
	httpx.JSON(w, http.StatusOK, saved.WithWarnings(result.Warnings))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	// DELETE SONG, A PUBLISHED SONG MUST BE UNPUBLISHED FIRST BECAUSE PUBLIC LINKS USE ITS SLUG
	err := h.svc.Delete(r.Context(), id)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, constant.CodeNotFound, constant.MsgSongNotFound, nil)
		return
	case errors.Is(err, ErrPublished):
		httpx.Error(w, http.StatusConflict, constant.CodeSongPublished, constant.MsgSongPublishedClient, nil)
		return
	case err != nil:
		httpx.InternalError(w, r, err)
		return
	}
	// SUCCESS DELETE SONG, NOTHING LEFT TO RETURN
	w.WriteHeader(http.StatusNoContent)
}

// parseID READS THE SONG ID FROM THE PATH, A REAL ID IS A POSITIVE WHOLE NUMBER, AND WRITES THE ERROR WHEN IT IS NOT
func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		httpx.Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, map[string]string{"id": constant.MsgIDInvalid})
		return 0, false
	}
	return id, true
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

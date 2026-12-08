package song

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
)

var (
	notFoundRule = httpx.ErrorRule{
		Err: ErrNotFound, Status: http.StatusNotFound,
		Code: constant.CodeNotFound, Message: constant.MsgSongNotFound,
	}
	publishedRule = httpx.ErrorRule{
		Err: ErrPublished, Status: http.StatusConflict,
		Code: constant.CodeSongPublished, Message: constant.MsgSongPublishedClient,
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
	r.Put("/{id}/lyrics", h.updateLyrics)
	r.Delete("/{id}", h.delete)
	return r
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	httpx.ServeList(w, r, h.svc.ListPublished)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	// GET PUBLISHED SONG BY SLUG
	song, err := h.svc.GetPublishedBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule)
		return
	}
	// SUCCESS GET SONG
	httpx.JSON(w, http.StatusOK, song)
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

	// GET SONG BY ID, ANY STATUS
	song, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule)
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
	if err != nil {
		httpx.WriteError(w, r, err, slugTakenRule(req.Slug))
		return
	}
	// SUCCESS CREATE SONG
	httpx.JSON(w, http.StatusCreated, song)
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
		httpx.Error(w, http.StatusUnprocessableEntity, constant.CodeValidationFailed, constant.MsgSongInvalid, errs)
		return
	}

	// UPDATE SONG
	song, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule, slugLockedRule(req.Slug), slugTakenRule(req.Slug))
		return
	}
	// SUCCESS UPDATE SONG
	httpx.JSON(w, http.StatusOK, song)
}

func (h *Handler) updateLyrics(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := httpx.ParseID(w, r)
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
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule)
		return
	}
	// SUCCESS UPDATE LYRICS, WARNINGS DO NOT BLOCK SAVING BUT ARE SHOWN TO THE EDITOR
	httpx.JSON(w, http.StatusOK, saved.WithWarnings(result.Warnings))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	// PARSE ID FROM PATH
	id, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	// DELETE SONG, A PUBLISHED SONG MUST BE UNPUBLISHED FIRST BECAUSE PUBLIC LINKS USE ITS SLUG
	err := h.svc.Delete(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err, notFoundRule, publishedRule)
		return
	}
	// SUCCESS DELETE SONG, NOTHING LEFT TO RETURN
	w.WriteHeader(http.StatusNoContent)
}

// slugTakenRule ANSWERS 409 AND SHOWS THE SLUG THAT IS ALREADY USED
func slugTakenRule(slug string) httpx.ErrorRule {
	return httpx.ErrorRule{
		Err: ErrSlugTaken, Status: http.StatusConflict,
		Code: constant.CodeSlugTaken, Message: constant.MsgSlugTakenClient,
		Details: map[string]string{"slug": slug},
	}
}

// slugLockedRule ANSWERS 409 AND SHOWS THE SLUG THAT CANNOT CHANGE
func slugLockedRule(slug string) httpx.ErrorRule {
	return httpx.ErrorRule{
		Err: ErrSlugLocked, Status: http.StatusConflict,
		Code: constant.CodeSlugLocked, Message: constant.MsgSlugLockedClient,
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

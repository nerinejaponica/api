package song

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
)

var (
	notFoundRule        = httpx.NotFound(ErrNotFound, constant.MsgSongNotFound)
	unknownRelationRule = httpx.ErrorRule{Err: ErrUnknownRelation, Status: http.StatusUnprocessableEntity, Code: constant.CodeValidationFailed, Message: constant.MsgRelationUnknown}
)

type Handler struct {
	svc       *Service
	coverBase string
}

// NewHandler BUILDS THE HANDLER, coverBase IS THE PUBLIC URL OF THE BUCKET AND IS EMPTY WHEN UPLOADS ARE NOT SET UP
func NewHandler(svc *Service, coverBase string) *Handler {
	return &Handler{svc: svc, coverBase: coverBase}
}

func (h *Handler) Routes() chi.Router {
	return httpx.PublicRoutes(h.svc.ListPublished, h.svc.GetPublishedBySlug, notFoundRule)
}

func (h *Handler) AdminRoutes() chi.Router {
	r := httpx.Admin[SaveRequest, *SaveRequest, Response, DetailResponse, MetadataResponse]{
		Taken:     httpx.Conflict(ErrSlugTaken, constant.CodeSlugTaken, constant.MsgSlugTakenClient),
		Locked:    httpx.Conflict(ErrSlugLocked, constant.CodeSlugLocked, constant.MsgSlugLockedClient),
		NotFound:  notFoundRule,
		Published: httpx.Conflict(ErrPublished, constant.CodeSongPublished, constant.MsgSongPublishedClient),
		Update:    h.svc.Update,
		Create:    h.svc.Create,
		Delete:    h.svc.Delete,
		Get:       h.svc.GetByID,
		List:      h.svc.ListAdmin,
		Default:   (*SaveRequest).DefaultStatus,
		Slug:      func(req SaveRequest) string { return req.Slug },
		Cover:     func(req SaveRequest) *string { return req.CoverURL },
		CoverBase: h.coverBase,
		Invalid:   constant.MsgSongInvalid,
	}.Routes()
	r.Put("/{id}/lyrics", h.updateLyrics)
	r.Put("/{id}/relations", h.updateRelations)
	return r
}

func (h *Handler) updateRelations(w http.ResponseWriter, r *http.Request) {
	httpx.ServeUpdate[RelationsRequest](w, r, constant.MsgRelationsInvalid, h.svc.UpdateRelations, func(RelationsRequest) []httpx.ErrorRule {
		return []httpx.ErrorRule{notFoundRule, unknownRelationRule}
	})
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

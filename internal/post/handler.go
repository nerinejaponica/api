package post

import (
	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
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
	return httpx.PublicRoutes(h.svc.ListPublished, h.svc.GetPublishedBySlug, httpx.NotFound(ErrNotFound, constant.MsgPostNotFound))
}

func (h *Handler) AdminRoutes() chi.Router {
	r := httpx.Admin[SaveRequest, *SaveRequest, Response, DetailResponse, DetailResponse]{
		NotFound:  httpx.NotFound(ErrNotFound, constant.MsgPostNotFound),
		Published: httpx.Conflict(ErrPublished, constant.CodePostPublished, constant.MsgPostPublishedClient),
		Taken:     httpx.Conflict(ErrSlugTaken, constant.CodeSlugTaken, constant.MsgSlugTakenPostClient),
		Locked:    httpx.Conflict(ErrSlugLocked, constant.CodeSlugLocked, constant.MsgSlugLockedPostClient),
		Delete:    h.svc.Delete,
		Update:    h.svc.Update,
		Create:    h.svc.Create,
		Get:       h.svc.GetByID,
		List:      h.svc.ListAdmin,
		Default:   (*SaveRequest).DefaultStatus,
		Slug:      func(req SaveRequest) string { return req.Slug },
		Cover:     func(req SaveRequest) *string { return req.CoverURL },
		CoverBase: h.coverBase,
		Invalid:   constant.MsgPostInvalid,
	}.Routes()
	r.Put("/{id}/tags", h.svc.Tags.Handler())
	return r
}

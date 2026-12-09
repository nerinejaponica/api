package post

import (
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
		Invalid:   constant.MsgPostInvalid,
	}.Routes()
	r.Put("/{id}/tags", h.svc.Tags.Handler())
	return r
}

package literature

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
	return httpx.PublicRoutes(h.svc.ListPublished, h.svc.GetPublishedBySlug, httpx.NotFound(ErrNotFound, constant.MsgLiteratureNotFound))
}

func (h *Handler) AdminRoutes() chi.Router {
	r := httpx.Admin[SaveRequest, *SaveRequest, Response, DetailResponse, DetailResponse]{
		Cover:     func(req SaveRequest) *string { return req.CoverURL },
		CoverBase: h.coverBase,
		Invalid:   constant.MsgLiteratureInvalid,
		Slug:      func(req SaveRequest) string { return req.Slug },
		Default:   (*SaveRequest).DefaultStatus,
		List:      h.svc.ListAdmin,
		Get:       h.svc.GetByID,
		Create:    h.svc.Create,
		Update:    h.svc.Update,
		Delete:    h.svc.Delete,
		NotFound:  httpx.NotFound(ErrNotFound, constant.MsgLiteratureNotFound),
		Published: httpx.Conflict(ErrPublished, constant.CodeLiteraturePublished, constant.MsgLiteraturePublishedClient),
		Taken:     httpx.Conflict(ErrSlugTaken, constant.CodeSlugTaken, constant.MsgSlugTakenLiteratureClient),
		Locked:    httpx.Conflict(ErrSlugLocked, constant.CodeSlugLocked, constant.MsgSlugLockedLiteratureClient),
	}.Routes()
	r.Put("/{id}/tags", h.svc.Tags.Handler())
	return r
}

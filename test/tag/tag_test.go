package tag_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/tag"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

const validBody = `{"slug":"sedih","name":"Sedih"}`

func newHandler(t *testing.T) (tag.Handler, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return tag.NewHandler(querier), querier
}

func TestList_ReturnsEveryTag(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListTags(gomock.Any()).Return([]db.Tag{{ID: 1, Slug: "sedih", Name: "Sedih"}, {ID: 2, Slug: "rindu", Name: "Rindu"}}, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	body := fixture.Decode[httpx.ListResponse[tag.Response]](t, rec)
	if rec.Code != http.StatusOK || len(body.Data) != 2 || body.Data[1].Slug != "rindu" || body.NextCursor != nil {
		t.Errorf("status = %d body = %+v, want 200 with two tags and no next cursor", rec.Code, body)
	}
}

func TestList_NoTagsIsAnEmptyList(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListTags(gomock.Any()).Return(nil, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	if rec.Code != http.StatusOK || rec.Body.String() != "{\"data\":[],\"next_cursor\":null}\n" {
		t.Errorf("status = %d body = %q, want 200 with an empty data list", rec.Code, rec.Body.String())
	}
}

func TestList_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListTags(gomock.Any()).Return(nil, errors.New("connection lost"))

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestCreate_ReturnsCreatedTag(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().CreateTag(gomock.Any(), db.CreateTagParams{Slug: "sedih", Name: "Sedih"}).Return(db.Tag{ID: 7, Slug: "sedih", Name: "Sedih"}, nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"  sedih ","name":" Sedih "}`)

	body := fixture.Decode[tag.Response](t, rec)
	if rec.Code != http.StatusCreated || body.ID != 7 || body.Name != "Sedih" {
		t.Errorf("status = %d body = %+v, want 201 with the created tag", rec.Code, body)
	}
}

func TestCreate_InvalidBodyIsUnprocessable(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"Bad Slug","name":""}`)

	got := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || got.Error.Code != "validation_failed" || got.Error.Details["slug"] == "" || got.Error.Details["name"] == "" {
		t.Errorf("status = %d body = %s, want 422 with slug and name details", rec.Code, rec.Body.String())
	}
}

func TestCreate_InvalidJSONIsBadRequest(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":`)

	if rec.Code != http.StatusBadRequest || fixture.DecodeError(t, rec).Error.Code != "invalid_json" {
		t.Errorf("status = %d body = %s, want 400 invalid_json", rec.Code, rec.Body.String())
	}
}

func TestCreate_TakenSlugIsConflict(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().CreateTag(gomock.Any(), gomock.Any()).Return(db.Tag{}, &pgconn.PgError{Code: constant.PgUniqueViolation})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", validBody)

	got := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusConflict || got.Error.Code != "slug_taken" || got.Error.Details["slug"] != "sedih" {
		t.Errorf("status = %d body = %s, want 409 slug_taken with the slug", rec.Code, rec.Body.String())
	}
}

func TestUpdate_ReturnsUpdatedTag(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().UpdateTag(gomock.Any(), db.UpdateTagParams{ID: 5, Slug: "sedih", Name: "Sedih"}).Return(db.Tag{ID: 5, Slug: "sedih", Name: "Sedih"}, nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/5", validBody)

	if rec.Code != http.StatusOK || fixture.Decode[tag.Response](t, rec).ID != 5 {
		t.Errorf("status = %d body = %s, want 200 with tag 5", rec.Code, rec.Body.String())
	}
}

func TestUpdate_UnknownIDIsNotFound(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().UpdateTag(gomock.Any(), gomock.Any()).Return(db.Tag{}, pgx.ErrNoRows)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/5", validBody)

	if rec.Code != http.StatusNotFound || fixture.DecodeError(t, rec).Error.Code != "not_found" {
		t.Errorf("status = %d body = %s, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestUpdate_TakenSlugIsConflict(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().UpdateTag(gomock.Any(), gomock.Any()).Return(db.Tag{}, &pgconn.PgError{Code: constant.PgUniqueViolation})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/5", validBody)

	if rec.Code != http.StatusConflict || fixture.DecodeError(t, rec).Error.Code != "slug_taken" {
		t.Errorf("status = %d body = %s, want 409 slug_taken", rec.Code, rec.Body.String())
	}
}

func TestUpdate_InvalidIDIsBadRequest(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/abc", validBody)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestDelete_UnusedTagIsNoContent(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().DeleteTag(gomock.Any(), int64(5)).Return(int64(1), nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodDelete, "/5", "")

	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("status = %d body = %q, want 204 without a body", rec.Code, rec.Body.String())
	}
}

func TestDelete_UnknownIDIsNotFound(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().DeleteTag(gomock.Any(), int64(5)).Return(int64(0), nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodDelete, "/5", "")

	if rec.Code != http.StatusNotFound || fixture.DecodeError(t, rec).Error.Code != "not_found" {
		t.Errorf("status = %d body = %s, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestDelete_TagStillInUseIsConflict(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().DeleteTag(gomock.Any(), int64(5)).Return(int64(0), &pgconn.PgError{Code: constant.PgForeignKeyViolation})

	rec := fixture.Send(h.AdminRoutes(), http.MethodDelete, "/5", "")

	if rec.Code != http.StatusConflict || fixture.DecodeError(t, rec).Error.Code != "taxonomy_in_use" {
		t.Errorf("status = %d body = %s, want 409 taxonomy_in_use", rec.Code, rec.Body.String())
	}
}

func TestDelete_DatabaseErrorIsInternalError(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().DeleteTag(gomock.Any(), int64(5)).Return(int64(0), errors.New("connection lost"))

	rec := fixture.Send(h.AdminRoutes(), http.MethodDelete, "/5", "")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestRoutes_PublicRouterHasNoWriteRoutes(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.Routes(), http.MethodPost, "/", validBody)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestRoutes_AdminRouterHasNoListRoute(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodGet, "/", "")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

package setting_test

import (
	"errors"
	"net/http"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/setting"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

func newHandler(t *testing.T) (setting.Handler, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return setting.NewHandler(setting.NewService(querier)), querier
}

func TestHandlerGet_ReturnsSettingsAsObject(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListSiteSettings(gomock.Any()).Return([]db.SiteSetting{{Key: "site_title", Value: "Nerine"}}, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	body := fixture.Decode[setting.Response](t, rec)
	if rec.Code != http.StatusOK || body.Data["site_title"] != "Nerine" {
		t.Errorf("status = %d, body = %v, want 200 with site_title", rec.Code, body)
	}
}

func TestHandlerGet_EmptyIsEmptyObject(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListSiteSettings(gomock.Any()).Return(nil, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	if rec.Code != http.StatusOK || rec.Body.String() != "{\"data\":{}}\n" {
		t.Errorf("status = %d, body = %q, want {\"data\":{}}", rec.Code, rec.Body.String())
	}
}

func TestHandlerGet_QueryErrorIs500(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListSiteSettings(gomock.Any()).Return(nil, errors.New("boom"))

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	if rec.Code != http.StatusInternalServerError || fixture.DecodeError(t, rec).Error.Code != constant.CodeInternalError {
		t.Errorf("status = %d, want 500 internal_error", rec.Code)
	}
}

func TestHandlerPut_SavesTrimmedValuesAndReturnsEverySetting(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().UpsertSiteSettings(gomock.Any(), db.UpsertSiteSettingsParams{Keys: []string{"site_title"}, Values: []string{"Nerine"}}).Return(nil)
	querier.EXPECT().ListSiteSettings(gomock.Any()).Return([]db.SiteSetting{{Key: "site_title", Value: "Nerine"}, {Key: "tagline", Value: "x"}}, nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/", `{"settings":{"site_title":"  Nerine "}}`)

	body := fixture.Decode[setting.Response](t, rec)
	if rec.Code != http.StatusOK || len(body.Data) != 2 {
		t.Errorf("status = %d, body = %v, want 200 with 2 settings", rec.Code, body)
	}
}

func TestHandlerPut_InvalidJSONIs400(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/", `{"settings":`)

	if rec.Code != http.StatusBadRequest || fixture.DecodeError(t, rec).Error.Code != constant.CodeInvalidJSON {
		t.Errorf("status = %d, want 400 invalid_json", rec.Code)
	}
}

func TestHandlerPut_UnknownFieldIs400(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/", `{"settings":{"a":"1"},"extra":1}`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerPut_InvalidBodyIs422WithDetails(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/", `{"settings":{"Bad Key":"x","empty":" "}}`)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || body.Error.Code != constant.CodeValidationFailed || len(body.Error.Details) != 2 {
		t.Errorf("status = %d, body = %v, want 422 with 2 details", rec.Code, body)
	}
}

func TestHandlerPut_EmptyObjectIs422(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/", `{}`)

	if rec.Code != http.StatusUnprocessableEntity || fixture.DecodeError(t, rec).Error.Details["settings"] != constant.MsgFieldRequired {
		t.Errorf("status = %d, want 422 with settings required", rec.Code)
	}
}

func TestHandlerPut_SaveErrorIs500(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().UpsertSiteSettings(gomock.Any(), gomock.Any()).Return(errors.New("boom"))

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/", `{"settings":{"a":"1"}}`)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestHandlerPut_OtherMethodsAreNotRouted(t *testing.T) {
	h, _ := newHandler(t)

	post := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{}`)
	del := fixture.Send(h.Routes(), http.MethodDelete, "/", "")

	if post.Code != http.StatusMethodNotAllowed || del.Code != http.StatusMethodNotAllowed {
		t.Errorf("post = %d, delete = %d, want 405 for both", post.Code, del.Code)
	}
}

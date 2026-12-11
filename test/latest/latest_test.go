package latest_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/latest"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

func newHandler(t *testing.T) (latest.Handler, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return latest.NewHandler(latest.NewService(querier)), querier
}

func TestParseQuery_DefaultsToAllAndTwelve(t *testing.T) {
	query, errs := latest.ParseQuery(httptest.NewRequest(http.MethodGet, "/", nil))

	if len(errs) != 0 || query.Type != "all" || query.Limit != 12 {
		t.Errorf("query = %+v, errs = %v, want all and 12", query, errs)
	}
}

func TestParseQuery_ReadsTypeAndLimit(t *testing.T) {
	query, errs := latest.ParseQuery(httptest.NewRequest(http.MethodGet, "/?type=literature&limit=50", nil))

	if len(errs) != 0 || query.Type != "literature" || query.Limit != 50 {
		t.Errorf("query = %+v, errs = %v, want literature and 50", query, errs)
	}
}

func TestParseQuery_RejectsUnknownTypeAndBadLimits(t *testing.T) {
	for _, target := range []string{"/?type=video", "/?limit=0", "/?limit=51", "/?limit=abc"} {
		_, errs := latest.ParseQuery(httptest.NewRequest(http.MethodGet, target, nil))

		if len(errs) != 1 {
			t.Errorf("%s: errs = %v, want one error", target, errs)
		}
	}
}

func TestParseQuery_ReportsBothFieldsAtOnce(t *testing.T) {
	_, errs := latest.ParseQuery(httptest.NewRequest(http.MethodGet, "/?type=video&limit=0", nil))

	if errs["type"] != constant.MsgLatestTypeInvalid || errs["limit"] == "" {
		t.Errorf("errs = %v, want type and limit", errs)
	}
}

func TestHandlerGet_PassesTypeAndLimitToQuery(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListLatest(gomock.Any(), db.ListLatestParams{Kind: "post", PageSize: 5}).Return(nil, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/?type=post&limit=5", "")

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestHandlerGet_MapsRowsIntoItems(t *testing.T) {
	h, querier := newHandler(t)
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	querier.EXPECT().ListLatest(gomock.Any(), db.ListLatestParams{Kind: "all", PageSize: 12}).Return([]db.ListLatestRow{
		{Type: "song", ID: 1, Slug: "yoru-ni-kakeru", Title: "夜に駆ける", Summary: pgtype.Text{String: "lagu", Valid: true}, PublishedAt: &at},
		{Type: "literature", ID: 2, Slug: "ningen", Title: "人間失格", CoverUrl: pgtype.Text{String: "https://img/x.jpg", Valid: true}, PublishedAt: &at},
	}, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	body := fixture.Decode[latest.Response](t, rec)
	if rec.Code != http.StatusOK || len(body.Data) != 2 {
		t.Fatalf("status = %d, body = %v, want 200 with 2 items", rec.Code, body)
	}
	first, second := body.Data[0], body.Data[1]
	if first.Type != "song" || first.Title != "夜に駆ける" || first.Summary == nil || *first.Summary != "lagu" || first.CoverURL != nil {
		t.Errorf("first = %+v, want song with summary and no cover", first)
	}
	if second.Type != "literature" || second.Summary != nil || second.CoverURL == nil || *second.CoverURL != "https://img/x.jpg" {
		t.Errorf("second = %+v, want literature with cover and no summary", second)
	}
}

func TestHandlerGet_EmptyIsEmptyList(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListLatest(gomock.Any(), gomock.Any()).Return(nil, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	if rec.Code != http.StatusOK || rec.Body.String() != "{\"data\":[]}\n" {
		t.Errorf("status = %d, body = %q, want {\"data\":[]}", rec.Code, rec.Body.String())
	}
}

func TestHandlerGet_InvalidQueryIs400(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/?type=video", "")

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusBadRequest || body.Error.Code != constant.CodeInvalidQuery || body.Error.Details["type"] == "" {
		t.Errorf("status = %d, body = %+v, want 400 invalid_query with details.type", rec.Code, body)
	}
}

func TestHandlerGet_QueryErrorIs500(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListLatest(gomock.Any(), gomock.Any()).Return(nil, errors.New("boom"))

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	if rec.Code != http.StatusInternalServerError || fixture.DecodeError(t, rec).Error.Code != constant.CodeInternalError {
		t.Errorf("status = %d, want 500 internal_error", rec.Code)
	}
}

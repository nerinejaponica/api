package source_test

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/source"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

func newHandler(t *testing.T) (source.Handler, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return source.NewHandler(querier), querier
}

func TestList_MapsTheKind(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListSources(gomock.Any()).Return([]db.Source{{ID: 1, Slug: "kimi-no-na-wa", NameJa: "君の名は。", Kind: "anime"}}, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	body := fixture.Decode[httpx.ListResponse[source.Response]](t, rec)
	if len(body.Data) != 1 || body.Data[0].Kind != "anime" || body.Data[0].NameRomaji != nil {
		t.Errorf("body = %+v, want one anime source without romaji", body)
	}
}

func TestCreate_WithoutKindIsLainnya(t *testing.T) {
	h, querier := newHandler(t)
	want := db.CreateSourceParams{Slug: "single", NameJa: "シングル", Kind: "lainnya"}
	querier.EXPECT().CreateSource(gomock.Any(), want).Return(db.Source{ID: 2, Slug: "single", NameJa: "シングル", Kind: "lainnya"}, nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"single","name_ja":"シングル"}`)

	if rec.Code != http.StatusCreated || fixture.Decode[source.Response](t, rec).Kind != "lainnya" {
		t.Errorf("status = %d body = %s, want 201 with kind lainnya", rec.Code, rec.Body.String())
	}
}

func TestCreate_UnknownKindIsUnprocessable(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"single","name_ja":"シングル","kind":"film"}`)

	if rec.Code != http.StatusUnprocessableEntity || fixture.DecodeError(t, rec).Error.Details["kind"] == "" {
		t.Errorf("status = %d body = %s, want 422 with a kind detail", rec.Code, rec.Body.String())
	}
}

func TestUpdate_KindIsRequired(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/2", `{"slug":"single","name_ja":"シングル"}`)

	if rec.Code != http.StatusUnprocessableEntity || fixture.DecodeError(t, rec).Error.Details["kind"] == "" {
		t.Errorf("status = %d body = %s, want 422 because an update never defaults the kind", rec.Code, rec.Body.String())
	}
}

func TestUpdate_ReplacesTheKind(t *testing.T) {
	h, querier := newHandler(t)
	want := db.UpdateSourceParams{ID: 2, Slug: "single", NameJa: "シングル", Kind: "album"}
	querier.EXPECT().UpdateSource(gomock.Any(), want).Return(db.Source{ID: 2, Slug: "single", NameJa: "シングル", Kind: "album"}, nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/2", `{"slug":"single","name_ja":"シングル","kind":"album"}`)

	if rec.Code != http.StatusOK || fixture.Decode[source.Response](t, rec).Kind != "album" {
		t.Errorf("status = %d body = %s, want 200 with kind album", rec.Code, rec.Body.String())
	}
}

func TestDelete_SourceStillInUseSaysSo(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().DeleteSource(gomock.Any(), int64(2)).Return(int64(0), fixture.ForeignKeyViolation())

	rec := fixture.Send(h.AdminRoutes(), http.MethodDelete, "/2", "")

	got := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusConflict || got.Error.Message != "Sumber masih dipakai lagu. Lepas dari lagu dulu sebelum menghapus." {
		t.Errorf("status = %d body = %s, want 409 about sources", rec.Code, rec.Body.String())
	}
}

func TestUpdate_TakenSlugIsConflictWithTheSlug(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().UpdateSource(gomock.Any(), gomock.Any()).Return(db.Source{}, &pgconn.PgError{Code: constant.PgUniqueViolation})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/2", `{"slug":"single","name_ja":"シングル","kind":"album"}`)

	got := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusConflict || got.Error.Details["slug"] != "single" || got.Error.Message != "Slug sudah dipakai sumber lain." {
		t.Errorf("status = %d body = %s, want 409 about the slug of a source", rec.Code, rec.Body.String())
	}
}

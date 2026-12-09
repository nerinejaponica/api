package artist_test

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/artist"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

func newHandler(t *testing.T) (artist.Handler, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return artist.NewHandler(querier), querier
}

func TestList_MapsTheRomajiOrNull(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().ListArtists(gomock.Any()).Return([]db.Artist{
		{ID: 1, Slug: "yoasobi", NameJa: "YOASOBI", NameRomaji: pgtype.Text{String: "Yoasobi", Valid: true}},
		{ID: 2, Slug: "ado", NameJa: "Ado"},
	}, nil)

	rec := fixture.Send(h.Routes(), http.MethodGet, "/", "")

	body := fixture.Decode[httpx.ListResponse[artist.Response]](t, rec)
	if len(body.Data) != 2 || body.Data[0].NameRomaji == nil || *body.Data[0].NameRomaji != "Yoasobi" || body.Data[1].NameRomaji != nil {
		t.Errorf("body = %+v, want the romaji of the first artist and null for the second", body)
	}
}

func TestCreate_SendsTheRomajiAsNullWhenBlank(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().CreateArtist(gomock.Any(), db.CreateArtistParams{Slug: "ado", NameJa: "Ado"}).Return(db.Artist{ID: 3, Slug: "ado", NameJa: "Ado"}, nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"ado","name_ja":"Ado","name_romaji":"   "}`)

	if rec.Code != http.StatusCreated || fixture.Decode[artist.Response](t, rec).NameRomaji != nil {
		t.Errorf("status = %d body = %s, want 201 with a null romaji", rec.Code, rec.Body.String())
	}
}

func TestCreate_SendsTheRomajiWhenGiven(t *testing.T) {
	h, querier := newHandler(t)
	want := db.CreateArtistParams{Slug: "yoasobi", NameJa: "YOASOBI", NameRomaji: pgtype.Text{String: "Yoasobi", Valid: true}}
	querier.EXPECT().CreateArtist(gomock.Any(), want).Return(db.Artist{ID: 1, Slug: "yoasobi", NameJa: "YOASOBI", NameRomaji: want.NameRomaji}, nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"yoasobi","name_ja":"YOASOBI","name_romaji":"Yoasobi"}`)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d body = %s, want 201", rec.Code, rec.Body.String())
	}
}

func TestCreate_MissingNameIsUnprocessable(t *testing.T) {
	h, _ := newHandler(t)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"ado"}`)

	got := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || got.Error.Details["name_ja"] == "" {
		t.Errorf("status = %d body = %s, want 422 with a name_ja detail", rec.Code, rec.Body.String())
	}
}

func TestCreate_TooLongRomajiIsUnprocessable(t *testing.T) {
	h, _ := newHandler(t)
	long := make([]byte, 201)
	for i := range long {
		long[i] = 'a'
	}

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"ado","name_ja":"Ado","name_romaji":"`+string(long)+`"}`)

	if rec.Code != http.StatusUnprocessableEntity || fixture.DecodeError(t, rec).Error.Details["name_romaji"] == "" {
		t.Errorf("status = %d body = %s, want 422 with a name_romaji detail", rec.Code, rec.Body.String())
	}
}

func TestUpdate_ReplacesTheRomaji(t *testing.T) {
	h, querier := newHandler(t)
	want := db.UpdateArtistParams{ID: 4, Slug: "ado", NameJa: "Ado", NameRomaji: pgtype.Text{String: "Ado", Valid: true}}
	querier.EXPECT().UpdateArtist(gomock.Any(), want).Return(db.Artist{ID: 4, Slug: "ado", NameJa: "Ado", NameRomaji: want.NameRomaji}, nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPut, "/4", `{"slug":"ado","name_ja":"Ado","name_romaji":"Ado"}`)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d body = %s, want 200", rec.Code, rec.Body.String())
	}
}

func TestDelete_ArtistStillInUseSaysSo(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().DeleteArtist(gomock.Any(), int64(4)).Return(int64(0), fixture.ForeignKeyViolation())

	rec := fixture.Send(h.AdminRoutes(), http.MethodDelete, "/4", "")

	got := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusConflict || got.Error.Code != "taxonomy_in_use" || got.Error.Message != "Artis masih dipakai lagu. Lepas dari lagu dulu sebelum menghapus." {
		t.Errorf("status = %d body = %s, want 409 taxonomy_in_use about artists", rec.Code, rec.Body.String())
	}
}

func TestCreate_TakenSlugIsConflictWithTheSlug(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().CreateArtist(gomock.Any(), gomock.Any()).Return(db.Artist{}, &pgconn.PgError{Code: constant.PgUniqueViolation})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"slug":"ado","name_ja":"Ado"}`)

	got := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusConflict || got.Error.Details["slug"] != "ado" || got.Error.Message != "Slug sudah dipakai artis lain." {
		t.Errorf("status = %d body = %s, want 409 about the slug of an artist", rec.Code, rec.Body.String())
	}
}

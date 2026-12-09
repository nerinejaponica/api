package song_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/song"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

const validRelationsBody = `{"artist_ids":[1],"source_ids":[3],"tag_ids":[5]}`

func expectRelationLists(querier *mock.MockQuerier, id int64) {
	querier.EXPECT().ListSongArtists(gomock.Any(), id).Return([]db.Artist{{ID: 1, Slug: "zun", NameJa: "ZUN"}}, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), id).Return([]db.Source{{ID: 3, Slug: "touhou", NameJa: "東方", Kind: "game"}}, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), id).Return([]db.Tag{{ID: 5, Slug: "bgm", Name: "BGM"}}, nil)
}

func TestHandlerUpdateRelations_ReturnsTheRelationsAfterTheChange(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(7), nil)
	expectRelationLists(querier, 5)

	rec := fixture.Send(h, http.MethodPut, "/5/relations", validRelationsBody)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body = %s", rec.Code, rec.Body.String())
	}
	got := fixture.Decode[song.RelationsResponse](t, rec)
	if len(got.Artists) != 1 || got.Artists[0].Slug != "zun" || len(got.Sources) != 1 || len(got.Tags) != 1 {
		t.Errorf("got %+v, want one artist, one source and one tag", got)
	}
}

func TestHandlerUpdateRelations_EmptyListsClearTheRelations(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), db.ReplaceSongRelationsParams{
		SongID: 5, ArtistIds: []int64{}, SourceIds: []int64{}, TagIds: []int64{},
	}).Return(int64(5), nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(5)).Return(nil, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), int64(5)).Return(nil, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), int64(5)).Return(nil, nil)

	rec := fixture.Send(h, http.MethodPut, "/5/relations", `{"artist_ids":[],"source_ids":[],"tag_ids":[]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != `{"artists":[],"sources":[],"tags":[]}` {
		t.Errorf("body = %s, want three empty lists", rec.Body.String())
	}
}

func TestHandlerUpdateRelations_ListLeftOutIsUnprocessable(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := fixture.Send(h, http.MethodPut, "/5/relations", `{"artist_ids":[1],"tag_ids":[]}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422 because a list left out must not clear it", rec.Code)
	}
	body := fixture.DecodeError(t, rec)
	if body.Error.Code != constant.CodeValidationFailed || body.Error.Details["source_ids"] != constant.MsgFieldRequired {
		t.Errorf("error = %+v, want validation_failed with source_ids required", body.Error)
	}
}

func TestHandlerUpdateRelations_JSONNullIsTreatedAsLeftOut(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := fixture.Send(h, http.MethodPut, "/5/relations", `{"artist_ids":null,"source_ids":[],"tag_ids":[]}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
}

func TestHandlerUpdateRelations_RepeatedIDIsUnprocessable(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := fixture.Send(h, http.MethodPut, "/5/relations", `{"artist_ids":[1,1],"source_ids":[],"tag_ids":[]}`)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || body.Error.Details["artist_ids"] != constant.MsgIDDuplicate {
		t.Errorf("status = %d, error = %+v, want 422 with a duplicate id", rec.Code, body.Error)
	}
}

func TestHandlerUpdateRelations_UnknownFieldIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := fixture.Send(h, http.MethodPut, "/5/relations", `{"artist_ids":[],"source_ids":[],"tag_ids":[],"status":"published"}`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	if fixture.DecodeError(t, rec).Error.Code != constant.CodeInvalidJSON {
		t.Errorf("body = %s, want invalid_json", rec.Body.String())
	}
}

func TestHandlerUpdateRelations_InvalidPathIDIsBadRequest(t *testing.T) {
	h, _ := newAdminHandler(t)

	rec := fixture.Send(h, http.MethodPut, "/abc/relations", validRelationsBody)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerUpdateRelations_UnknownSongIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{}, pgx.ErrNoRows)

	rec := fixture.Send(h, http.MethodPut, "/5/relations", validRelationsBody)

	if rec.Code != http.StatusNotFound || fixture.DecodeError(t, rec).Error.Code != constant.CodeNotFound {
		t.Errorf("status = %d, body = %s, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdateRelations_UnknownSongWithEmptyListsIsNotFound(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(0), pgx.ErrNoRows)

	rec := fixture.Send(h, http.MethodPut, "/999999/relations", `{"artist_ids":[],"source_ids":[],"tag_ids":[]}`)

	if rec.Code != http.StatusNotFound || fixture.DecodeError(t, rec).Error.Code != constant.CodeNotFound {
		t.Errorf("status = %d, body = %s, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestHandlerUpdateRelations_UnknownIDIsUnprocessable(t *testing.T) {
	h, querier := newAdminHandler(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{ID: 5}, nil)

	rec := fixture.Send(h, http.MethodPut, "/5/relations", validRelationsBody)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || body.Error.Code != constant.CodeValidationFailed || body.Error.Message != constant.MsgRelationUnknown {
		t.Errorf("status = %d, error = %+v, want 422 validation_failed with the unknown relation message", rec.Code, body.Error)
	}
}

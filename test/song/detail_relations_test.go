package song_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
)

func TestGetByID_ReturnsArtistsSourcesAndTags(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "draft"}, nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(7)).Return([]db.Artist{{ID: 1, Slug: "zun", NameJa: "ZUN"}}, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), int64(7)).Return([]db.Source{{ID: 3, Slug: "touhou", NameJa: "東方", Kind: "game"}}, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), int64(7)).Return([]db.Tag{{ID: 5, Slug: "bgm", Name: "BGM"}}, nil)

	got, err := svc.GetByID(context.Background(), 7)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Artists) != 1 || got.Artists[0].Slug != "zun" || len(got.Sources) != 1 || got.Sources[0].Kind != "game" || len(got.Tags) != 1 || got.Tags[0].Name != "BGM" {
		t.Errorf("got %+v, want the artist, source and tag that were read", got)
	}
}

func TestGetPublishedBySlug_ReturnsArtistsSourcesAndTags(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "izayoi").Return(db.Song{ID: 1, Slug: "izayoi", Status: "published"}, nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(1)).Return([]db.Artist{{ID: 1, Slug: "zun", NameJa: "ZUN"}}, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), int64(1)).Return(nil, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), int64(1)).Return([]db.Tag{{ID: 5, Slug: "bgm", Name: "BGM"}}, nil)

	got, err := svc.GetPublishedBySlug(context.Background(), "izayoi")

	if err != nil || len(got.Artists) != 1 || len(got.Sources) != 0 || len(got.Tags) != 1 {
		t.Errorf("got %+v, err %v, want one artist, no source and one tag", got, err)
	}
}

func TestGetByID_NoRelationsAreEmptyListsNotNull(t *testing.T) {
	svc, querier := newService(t)
	expectNoRelations(querier)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Status: "draft"}, nil)

	got, err := svc.GetByID(context.Background(), 7)

	raw, _ := json.Marshal(got)
	var body map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &body) != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if string(body["artists"]) != "[]" || string(body["sources"]) != "[]" || string(body["tags"]) != "[]" {
		t.Errorf("artists = %s, sources = %s, tags = %s, want [] for all", body["artists"], body["sources"], body["tags"])
	}
}

func TestGetByID_ArtistsErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7}, nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(7)).Return(nil, dbErr)

	_, err := svc.GetByID(context.Background(), 7)

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap the database error", err)
	}
}

func TestGetByID_SourcesErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7}, nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(7)).Return(nil, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), int64(7)).Return(nil, dbErr)

	_, err := svc.GetByID(context.Background(), 7)

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap the database error", err)
	}
}

func TestGetByID_TagsErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7}, nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(7)).Return(nil, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), int64(7)).Return(nil, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), int64(7)).Return(nil, dbErr)

	_, err := svc.GetByID(context.Background(), 7)

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap the database error", err)
	}
}

func TestHandlerDetail_ShowsRelationsNextToTheSong(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "izayoi").Return(db.Song{ID: 1, Slug: "izayoi", Status: "published"}, nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(1)).Return([]db.Artist{{ID: 1, Slug: "zun", NameJa: "ZUN"}}, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), int64(1)).Return([]db.Source{{ID: 3, Slug: "touhou", NameJa: "東方", Kind: "game"}}, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), int64(1)).Return([]db.Tag{{ID: 5, Slug: "bgm", Name: "BGM"}}, nil)

	rec := get(h, "/izayoi")

	var body struct {
		Slug    string `json:"slug"`
		Artists []struct {
			Slug string `json:"slug"`
		} `json:"artists"`
		Sources []struct {
			Kind string `json:"kind"`
		} `json:"sources"`
		Tags []struct {
			Name string `json:"name"`
		} `json:"tags"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil {
		t.Fatalf("status = %d, body = %s, want 200", rec.Code, rec.Body.String())
	}
	if body.Slug != "izayoi" || len(body.Artists) != 1 || body.Artists[0].Slug != "zun" || len(body.Sources) != 1 || body.Sources[0].Kind != "game" || len(body.Tags) != 1 || body.Tags[0].Name != "BGM" {
		t.Errorf("body = %s, want the song with its artist, source and tag", rec.Body.String())
	}
}

func TestHandlerDetail_RelationsErrorIsInternalServerError(t *testing.T) {
	h, querier := newHandler(t)
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "izayoi").Return(db.Song{ID: 1, Status: "published"}, nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(1)).Return(nil, errors.New("connection lost"))

	rec := get(h, "/izayoi")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

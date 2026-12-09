package song_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/song"
	"github.com/nerinejaponica/api/test/fixture"
)

func TestUpdateRelations_SendsEveryListInOneStatement(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ReplaceSongRelationsParams
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.ReplaceSongRelationsParams) (int64, error) {
			sent = arg
			return arg.SongID, nil
		})
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(7)).Return(nil, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), int64(7)).Return(nil, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), int64(7)).Return(nil, nil)
	req := song.RelationsRequest{ArtistIDs: []int64{1, 2}, SourceIDs: []int64{3}, TagIDs: []int64{}}

	_, err := svc.UpdateRelations(context.Background(), 7, req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.SongID != 7 || len(sent.ArtistIds) != 2 || len(sent.SourceIds) != 1 || sent.TagIds == nil || len(sent.TagIds) != 0 {
		t.Errorf("sent = %+v, want song 7, two artists, one source and an empty non-nil tag list", sent)
	}
}

func TestUpdateRelations_ReturnsTheListsAfterTheChange(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(7), nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), int64(7)).Return([]db.Artist{{ID: 1, Slug: "zun", NameJa: "ZUN"}}, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), int64(7)).Return([]db.Source{{ID: 3, Slug: "touhou", NameJa: "東方", Kind: "game"}}, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), int64(7)).Return([]db.Tag{{ID: 5, Slug: "bgm", Name: "BGM"}}, nil)

	got, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Artists) != 1 || got.Artists[0].Slug != "zun" || len(got.Sources) != 1 || got.Sources[0].Kind != "game" || len(got.Tags) != 1 || got.Tags[0].Name != "BGM" {
		t.Errorf("got %+v, want the artist, source and tag that were read", got)
	}
}

func TestUpdateRelations_NoRelationsAreEmptyListsNotNull(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(7), nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), gomock.Any()).Return(nil, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), gomock.Any()).Return(nil, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), gomock.Any()).Return(nil, nil)

	got, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.Artists == nil || got.Sources == nil || got.Tags == nil {
		t.Errorf("got %+v, want three empty non-nil lists", got)
	}
}

func TestUpdateRelations_MissingSongWithNoRowToWriteIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(0), pgx.ErrNoRows)

	_, err := svc.UpdateRelations(context.Background(), 999999, song.RelationsRequest{ArtistIDs: []int64{}, SourceIDs: []int64{}, TagIDs: []int64{}})

	if !errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateRelations_UnknownIDWithExistingSongIsUnknownRelation(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7}, nil)

	_, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if !errors.Is(err, song.ErrUnknownRelation) {
		t.Errorf("err = %v, want ErrUnknownRelation", err)
	}
}

func TestUpdateRelations_UnknownSongIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{}, pgx.ErrNoRows)

	_, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if !errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateRelations_DatabaseErrorWhileCheckingTheSongIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection reset")
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(0), fixture.ForeignKeyViolation())
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{}, boom)

	_, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if !errors.Is(err, boom) || errors.Is(err, song.ErrUnknownRelation) || errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want the database error and no known error", err)
	}
}

func TestUpdateRelations_DatabaseErrorOnReplaceIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection reset")
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(0), boom)

	_, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestUpdateRelations_DatabaseErrorWhileReadingArtistsIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection reset")
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(7), nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), gomock.Any()).Return(nil, boom)

	_, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestUpdateRelations_DatabaseErrorWhileReadingSourcesIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection reset")
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(7), nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), gomock.Any()).Return(nil, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), gomock.Any()).Return(nil, boom)

	_, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestUpdateRelations_DatabaseErrorWhileReadingTagsIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection reset")
	querier.EXPECT().ReplaceSongRelations(gomock.Any(), gomock.Any()).Return(int64(7), nil)
	querier.EXPECT().ListSongArtists(gomock.Any(), gomock.Any()).Return(nil, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), gomock.Any()).Return(nil, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), gomock.Any()).Return(nil, boom)

	_, err := svc.UpdateRelations(context.Background(), 7, song.RelationsRequest{})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the database error", err)
	}
}

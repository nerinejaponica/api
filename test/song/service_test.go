package song_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/lyrics"
	"github.com/nerinejaponica/api/internal/song"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

// newService BUILDS A SERVICE ON TOP OF A MOCKED DATABASE
func expectNoRelations(querier *mock.MockQuerier) {
	querier.EXPECT().ListSongArtists(gomock.Any(), gomock.Any()).Return(nil, nil)
	querier.EXPECT().ListSongSources(gomock.Any(), gomock.Any()).Return(nil, nil)
	querier.EXPECT().ListSongTags(gomock.Any(), gomock.Any()).Return(nil, nil)
}

func newService(t *testing.T) (*song.Service, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return song.NewService(querier), querier
}

func TestListPublished_MapsRowsToResponses(t *testing.T) {
	svc, querier := newService(t)
	publishedAt := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListPublishedSongs(gomock.Any(), gomock.Any()).Return([]db.ListPublishedSongsRow{
		{ID: 1, Slug: "izayoi", TitleJa: "十六夜", Status: "published", PublishedAt: &publishedAt},
	}, nil)

	got, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 20})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 1 || got.Data[0].ID != 1 || got.Data[0].Slug != "izayoi" || got.Data[0].TitleJA != "十六夜" {
		t.Errorf("got %+v, want one song izayoi", got.Data)
	}
	if got.NextCursor != nil {
		t.Errorf("next_cursor = %v, want nil on the last page", *got.NextCursor)
	}
}

func TestListPublished_FirstPageSendsNoCursorAndFetchesOneExtraRow(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ListPublishedSongsParams
	querier.EXPECT().ListPublishedSongs(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListPublishedSongsParams) ([]db.ListPublishedSongsRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListPublished(context.Background(), httpx.Page{Limit: 5})

	if sent.PageSize != 6 {
		t.Errorf("page size = %d, want 6 (limit + 1)", sent.PageSize)
	}
	if sent.CursorPublishedAt != nil || sent.CursorID.Valid {
		t.Errorf("cursor = %v/%v, want none on first page", sent.CursorPublishedAt, sent.CursorID)
	}
}

func TestListPublished_PassesCursorToQuery(t *testing.T) {
	svc, querier := newService(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	var sent db.ListPublishedSongsParams
	querier.EXPECT().ListPublishedSongs(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListPublishedSongsParams) ([]db.ListPublishedSongsRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListPublished(context.Background(), httpx.Page{Limit: 5, Cursor: &httpx.Cursor{PublishedAt: &at, ID: 7}})

	if sent.CursorPublishedAt == nil || !sent.CursorPublishedAt.Equal(at) {
		t.Errorf("cursor published_at = %v, want %v", sent.CursorPublishedAt, at)
	}
	if !sent.CursorID.Valid || sent.CursorID.Int64 != 7 {
		t.Errorf("cursor id = %+v, want 7", sent.CursorID)
	}
}

func TestListPublished_ExtraRowIsCutAndGivesNextCursor(t *testing.T) {
	svc, querier := newService(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListPublishedSongs(gomock.Any(), gomock.Any()).Return([]db.ListPublishedSongsRow{
		{ID: 3, Slug: "c", PublishedAt: &at},
		{ID: 2, Slug: "b", PublishedAt: &at},
		{ID: 1, Slug: "a", PublishedAt: &at},
	}, nil)

	got, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 2})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 2 || got.Data[1].ID != 2 {
		t.Fatalf("data = %+v, want ids 3 and 2", got.Data)
	}
	if got.NextCursor == nil {
		t.Fatal("next_cursor = nil, want a cursor")
	}
	cursor, err := httpx.DecodeCursor(*got.NextCursor)
	if err != nil || cursor.ID != 2 {
		t.Errorf("cursor = %+v, err %v, want id 2 (last kept row)", cursor, err)
	}
}

func TestListPublished_NoRowsReturnsEmptyListNotNil(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListPublishedSongs(gomock.Any(), gomock.Any()).Return(nil, nil)

	got, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 20})

	if err != nil || got.Data == nil || len(got.Data) != 0 {
		t.Errorf("got %#v, err %v, want empty non-nil list", got.Data, err)
	}
}

func TestListPublished_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().ListPublishedSongs(gomock.Any(), gomock.Any()).Return(nil, dbErr)

	_, err := svc.ListPublished(context.Background(), httpx.Page{Limit: 20})

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap %v", err, dbErr)
	}
}

func TestGetPublishedBySlug_MapsNullableColumns(t *testing.T) {
	svc, querier := newService(t)
	expectNoRelations(querier)
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "izayoi").Return(db.Song{
		ID: 1, Slug: "izayoi", TitleJa: "十六夜", Status: "published",
		TitleRomaji: pgtype.Text{String: "Izayoi", Valid: true},
		Year:        pgtype.Int2{Int16: 2020, Valid: true},
		Lyrics:      json.RawMessage(`{"schemaVersion":1,"stanzas":[]}`),
	}, nil)

	got, err := svc.GetPublishedBySlug(context.Background(), "izayoi")

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.TitleRomaji == nil || *got.TitleRomaji != "Izayoi" {
		t.Errorf("title_romaji = %v, want Izayoi", got.TitleRomaji)
	}
	if got.Year == nil || *got.Year != 2020 {
		t.Errorf("year = %v, want 2020", got.Year)
	}
	if got.Album != nil || got.CoverURL != nil {
		t.Errorf("album/cover = %v/%v, want nil for NULL columns", got.Album, got.CoverURL)
	}
	if string(got.Lyrics) != `{"schemaVersion":1,"stanzas":[]}` {
		t.Errorf("lyrics = %s, want it passed through", got.Lyrics)
	}
}

func TestGetPublishedBySlug_NoRowsIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "missing").Return(db.Song{}, pgx.ErrNoRows)

	_, err := svc.GetPublishedBySlug(context.Background(), "missing")

	if !errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetPublishedBySlug_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetPublishedSongBySlug(gomock.Any(), "izayoi").Return(db.Song{}, dbErr)

	_, err := svc.GetPublishedBySlug(context.Background(), "izayoi")

	if !errors.Is(err, dbErr) || errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want a wrapped database error, not ErrNotFound", err)
	}
}

func TestCreate_DraftHasNoPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateSongParams
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.CreateSongParams) (db.Song, error) {
			sent = arg
			return db.Song{ID: 1, Slug: arg.Slug, TitleJa: arg.TitleJa, Status: arg.Status}, nil
		})

	got, err := svc.Create(context.Background(), song.SaveRequest{Slug: "izayoi", TitleJA: "十六夜", Status: song.StatusDraft})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.PublishedAt != nil || got.PublishedAt != nil {
		t.Errorf("published_at sent %v, returned %v, want nil for a draft", sent.PublishedAt, got.PublishedAt)
	}
}

func TestCreate_PublishedSetsPublishedAtToNow(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateSongParams
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.CreateSongParams) (db.Song, error) {
			sent = arg
			return db.Song{ID: 1, Slug: arg.Slug, Status: arg.Status, PublishedAt: arg.PublishedAt}, nil
		})
	before := time.Now().UTC().Add(-time.Second)

	_, err := svc.Create(context.Background(), song.SaveRequest{Slug: "izayoi", TitleJA: "十六夜", Status: song.StatusPublished})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.PublishedAt == nil || sent.PublishedAt.Before(before) {
		t.Errorf("published_at = %v, want a time close to now", sent.PublishedAt)
	}
}

func TestCreate_UniqueViolationBecomesSlugTaken(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).Return(db.Song{}, &pgconn.PgError{Code: "23505"})

	_, err := svc.Create(context.Background(), song.SaveRequest{Slug: "izayoi", TitleJA: "十六夜", Status: song.StatusDraft})

	if !errors.Is(err, song.ErrSlugTaken) {
		t.Errorf("err = %v, want ErrSlugTaken", err)
	}
}

func TestCreate_OtherDatabaseErrorIsWrappedNotSlugTaken(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).Return(db.Song{}, dbErr)

	_, err := svc.Create(context.Background(), song.SaveRequest{Slug: "izayoi", TitleJA: "十六夜", Status: song.StatusDraft})

	if !errors.Is(err, dbErr) || errors.Is(err, song.ErrSlugTaken) {
		t.Errorf("err = %v, want it to wrap %v and not be ErrSlugTaken", err, dbErr)
	}
}

func TestListAdmin_MapsDraftAndPublishedRows(t *testing.T) {
	svc, querier := newService(t)
	publishedAt := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListAdminSongs(gomock.Any(), gomock.Any()).Return([]db.ListAdminSongsRow{
		{ID: 2, Slug: "draft-song", TitleJa: "下書き", Status: "draft"},
		{ID: 1, Slug: "izayoi", TitleJa: "十六夜", Status: "published", PublishedAt: &publishedAt},
	}, nil)

	got, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 20})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 2 || got.Data[0].Status != "draft" || got.Data[0].PublishedAt != nil {
		t.Errorf("data = %+v, want a draft without published_at first", got.Data)
	}
	if got.Data[1].Status != "published" || got.Data[1].PublishedAt == nil {
		t.Errorf("data = %+v, want a published song with published_at second", got.Data)
	}
	if got.NextCursor != nil {
		t.Errorf("next_cursor = %v, want nil on the last page", *got.NextCursor)
	}
}

func TestListAdmin_FirstPageSendsNoCursorAndFetchesOneExtraRow(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ListAdminSongsParams
	querier.EXPECT().ListAdminSongs(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListAdminSongsParams) ([]db.ListAdminSongsRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListAdmin(context.Background(), httpx.Page{Limit: 5})

	if sent.PageSize != 6 {
		t.Errorf("page size = %d, want 6 (limit + 1)", sent.PageSize)
	}
	if sent.CursorID.Valid {
		t.Errorf("cursor id = %+v, want none on first page", sent.CursorID)
	}
}

func TestListAdmin_PassesCursorIDToQuery(t *testing.T) {
	svc, querier := newService(t)
	var sent db.ListAdminSongsParams
	querier.EXPECT().ListAdminSongs(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, p db.ListAdminSongsParams) ([]db.ListAdminSongsRow, error) {
			sent = p
			return nil, nil
		})

	_, _ = svc.ListAdmin(context.Background(), httpx.Page{Limit: 5, Cursor: &httpx.Cursor{ID: 7}})

	if !sent.CursorID.Valid || sent.CursorID.Int64 != 7 {
		t.Errorf("cursor id = %+v, want 7", sent.CursorID)
	}
}

func TestListAdmin_ExtraRowIsCutAndCursorHasIDOnly(t *testing.T) {
	svc, querier := newService(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().ListAdminSongs(gomock.Any(), gomock.Any()).Return([]db.ListAdminSongsRow{
		{ID: 3, Slug: "c", Status: "draft"},
		{ID: 2, Slug: "b", Status: "published", PublishedAt: &at},
		{ID: 1, Slug: "a", Status: "published", PublishedAt: &at},
	}, nil)

	got, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 2})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if len(got.Data) != 2 || got.Data[1].ID != 2 {
		t.Fatalf("data = %+v, want ids 3 and 2", got.Data)
	}
	if got.NextCursor == nil {
		t.Fatal("next_cursor = nil, want a cursor")
	}
	cursor, err := httpx.DecodeCursor(*got.NextCursor)
	if err != nil || cursor.ID != 2 || cursor.PublishedAt != nil {
		t.Errorf("cursor = %+v, err %v, want id 2 without published_at", cursor, err)
	}
}

func TestListAdmin_NoRowsReturnsEmptyListNotNil(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().ListAdminSongs(gomock.Any(), gomock.Any()).Return(nil, nil)

	got, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 20})

	if err != nil || got.Data == nil || len(got.Data) != 0 {
		t.Errorf("got %#v, err %v, want empty non-nil list", got.Data, err)
	}
}

func TestListAdmin_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().ListAdminSongs(gomock.Any(), gomock.Any()).Return(nil, dbErr)

	_, err := svc.ListAdmin(context.Background(), httpx.Page{Limit: 20})

	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want it to wrap %v", err, dbErr)
	}
}

func TestGetByID_ReturnsDraftSong(t *testing.T) {
	svc, querier := newService(t)
	expectNoRelations(querier)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{
		ID: 5, Slug: "draft-song", TitleJa: "下書き", Status: "draft",
		Year:   pgtype.Int2{Int16: 2021, Valid: true},
		Lyrics: json.RawMessage(`{"schemaVersion":1,"stanzas":[]}`),
	}, nil)

	got, err := svc.GetByID(context.Background(), 5)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.ID != 5 || got.Status != "draft" || got.PublishedAt != nil {
		t.Errorf("got %+v, want draft song 5 without published_at", got)
	}
	if got.Year == nil || *got.Year != 2021 || got.Album != nil {
		t.Errorf("year/album = %v/%v, want 2021 and nil for NULL column", got.Year, got.Album)
	}
}

func TestGetByID_NoRowsIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(999)).Return(db.Song{}, pgx.ErrNoRows)

	_, err := svc.GetByID(context.Background(), 999)

	if !errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetByID_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetSongByID(gomock.Any(), int64(5)).Return(db.Song{}, dbErr)

	_, err := svc.GetByID(context.Background(), 5)

	if !errors.Is(err, dbErr) || errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want a wrapped database error, not ErrNotFound", err)
	}
}

func TestCreate_JSONColumnsDefaultToEmptyValues(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateSongParams
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.CreateSongParams) (db.Song, error) {
			sent = arg
			return db.Song{ID: 1, Slug: arg.Slug, Status: arg.Status}, nil
		})

	_, err := svc.Create(context.Background(), song.SaveRequest{Slug: "izayoi", TitleJA: "十六夜", Status: song.StatusDraft})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if string(sent.MediaLinks) != `{}` || string(sent.Footnotes) != `[]` {
		t.Errorf("media_links/footnotes = %s/%s, want {} and []", sent.MediaLinks, sent.Footnotes)
	}
	if string(sent.Lyrics) != `{"schemaVersion":1,"stanzas":[]}` {
		t.Errorf("lyrics = %s, want an empty lyrics document", sent.Lyrics)
	}
}

func TestCreate_MapsOptionalColumnsToQuery(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateSongParams
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.CreateSongParams) (db.Song, error) {
			sent = arg
			return db.Song{ID: 1, Slug: arg.Slug, Status: arg.Status}, nil
		})
	req := validRequest()
	req.TitleRomaji = strPtr("Izayoi")
	req.TitleID = strPtr("Malam Keenam Belas")
	req.CoverURL = strPtr("https://example.com/cover.jpg")
	req.Year = int16Ptr(2020)
	req.Album = strPtr("Album")
	req.Description = strPtr("Deskripsi")
	req.Lyricist = strPtr("Penulis")
	req.Composer = strPtr("Komposer")

	_, err := svc.Create(context.Background(), req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.TitleRomaji.String != "Izayoi" || sent.TitleID.String != "Malam Keenam Belas" || sent.CoverUrl.String != "https://example.com/cover.jpg" {
		t.Errorf("titles/cover = %+v/%+v/%+v, want them passed on", sent.TitleRomaji, sent.TitleID, sent.CoverUrl)
	}
	if sent.Album.String != "Album" || sent.Description.String != "Deskripsi" || sent.Lyricist.String != "Penulis" || sent.Composer.String != "Komposer" {
		t.Errorf("album/description/lyricist/composer = %+v/%+v/%+v/%+v, want them passed on", sent.Album, sent.Description, sent.Lyricist, sent.Composer)
	}
	if !sent.Year.Valid || sent.Year.Int16 != 2020 {
		t.Errorf("year = %+v, want 2020", sent.Year)
	}
}

func TestCreate_NotSentOptionalColumnsAreNull(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateSongParams
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.CreateSongParams) (db.Song, error) {
			sent = arg
			return db.Song{ID: 1, Slug: arg.Slug, Status: arg.Status}, nil
		})

	_, _ = svc.Create(context.Background(), validRequest())

	if sent.TitleRomaji.Valid || sent.TitleID.Valid || sent.CoverUrl.Valid || sent.Album.Valid || sent.Year.Valid {
		t.Errorf("params = %+v, want NULL for every optional column", sent)
	}
}

func TestCreate_SendsMediaLinksAsGiven(t *testing.T) {
	svc, querier := newService(t)
	var sent db.CreateSongParams
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.CreateSongParams) (db.Song, error) {
			sent = arg
			return db.Song{ID: 1, Slug: arg.Slug, Status: arg.Status}, nil
		})
	req := validRequest()
	req.MediaLinks = json.RawMessage(`{"youtube":"https://youtu.be/x"}`)

	_, _ = svc.Create(context.Background(), req)

	if string(sent.MediaLinks) != `{"youtube":"https://youtu.be/x"}` {
		t.Errorf("media_links = %s, want the sent object", sent.MediaLinks)
	}
}

func TestCreate_ReturnsTheSavedRow(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().CreateSong(gomock.Any(), gomock.Any()).Return(db.Song{
		ID: 9, Slug: "izayoi", TitleJa: "十六夜", Status: "draft",
		Album:  pgtype.Text{String: "Album", Valid: true},
		Lyrics: json.RawMessage(`{"schemaVersion":1,"stanzas":[]}`),
	}, nil)

	got, err := svc.Create(context.Background(), validRequest())

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.ID != 9 || got.Slug != "izayoi" || got.Album == nil || *got.Album != "Album" {
		t.Errorf("got %+v, want the saved row mapped to a metadata response", got)
	}
}

// expectUpdateEcho MAKES THE MOCKED DATABASE SAVE EXACTLY WHAT IT RECEIVES AND REPORTS THE PARAMS
func expectUpdateEcho(querier *mock.MockQuerier, sent *db.UpdateSongParams) {
	querier.EXPECT().UpdateSong(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.UpdateSongParams) (db.Song, error) {
			*sent = arg
			return db.Song{
				ID: arg.ID, Slug: arg.Slug, TitleJa: arg.TitleJa, Status: arg.Status,
				PublishedAt: arg.PublishedAt, MediaLinks: arg.MediaLinks,
			}, nil
		})
}

func TestUpdate_UnknownIDIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{}, pgx.ErrNoRows)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdate_GetDatabaseErrorIsWrappedNotNotFound(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{}, dbErr)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, dbErr) || errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want it to wrap %v and not be ErrNotFound", err, dbErr)
	}
}

func TestUpdate_DraftStaysDraftWithoutPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "draft"}, nil)
	var sent db.UpdateSongParams
	expectUpdateEcho(querier, &sent)

	got, err := svc.Update(context.Background(), 7, validRequest())

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.ID != 7 || sent.PublishedAt != nil || got.PublishedAt != nil {
		t.Errorf("sent id %d, published_at sent %v, returned %v, want id 7 and nil for a draft", sent.ID, sent.PublishedAt, got.PublishedAt)
	}
}

func TestUpdate_FirstPublishSetsPublishedAtToNow(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "draft"}, nil)
	var sent db.UpdateSongParams
	expectUpdateEcho(querier, &sent)
	before := time.Now().UTC().Add(-time.Second)
	req := validRequest()
	req.Status = song.StatusPublished

	_, err := svc.Update(context.Background(), 7, req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.PublishedAt == nil || sent.PublishedAt.Before(before) {
		t.Errorf("published_at = %v, want a time close to now", sent.PublishedAt)
	}
}

func TestUpdate_EditingPublishedSongKeepsPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "published", PublishedAt: &first}, nil)
	var sent db.UpdateSongParams
	expectUpdateEcho(querier, &sent)
	req := validRequest()
	req.Status = song.StatusPublished
	req.TitleJA = "新しい題名"

	_, err := svc.Update(context.Background(), 7, req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.PublishedAt == nil || !sent.PublishedAt.Equal(first) {
		t.Errorf("published_at = %v, want the first publish time %v", sent.PublishedAt, first)
	}
}

func TestUpdate_UnpublishKeepsPublishedAt(t *testing.T) {
	svc, querier := newService(t)
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "published", PublishedAt: &first}, nil)
	var sent db.UpdateSongParams
	expectUpdateEcho(querier, &sent)
	req := validRequest()
	req.Status = song.StatusDraft

	got, err := svc.Update(context.Background(), 7, req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.Status != "draft" || sent.PublishedAt == nil || !sent.PublishedAt.Equal(first) {
		t.Errorf("status = %q, published_at = %v, want draft that keeps %v", got.Status, sent.PublishedAt, first)
	}
}

func TestUpdate_SlugCanChangeWhileNeverPublished(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "old-slug", Status: "draft"}, nil)
	var sent db.UpdateSongParams
	expectUpdateEcho(querier, &sent)

	got, err := svc.Update(context.Background(), 7, validRequest())

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.Slug != "izayoi" || got.Slug != "izayoi" {
		t.Errorf("slug sent %q, returned %q, want izayoi", sent.Slug, got.Slug)
	}
}

func TestUpdate_ChangingSlugAfterPublishIsLockedEvenWhenDraftAgain(t *testing.T) {
	svc, querier := newService(t)
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	// UpdateSong HAS NO EXPECTATION, SO THE TEST FAILS IF THE SERVICE CALLS IT
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "old-slug", Status: "draft", PublishedAt: &first}, nil)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, song.ErrSlugLocked) {
		t.Errorf("err = %v, want ErrSlugLocked", err)
	}
}

func TestUpdate_OptionalFieldsNotSentBecomeNull(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{
		ID: 7, Slug: "izayoi", Status: "draft", Album: pgtype.Text{String: "Album", Valid: true},
	}, nil)
	var sent db.UpdateSongParams
	expectUpdateEcho(querier, &sent)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.Album.Valid || sent.Year.Valid || sent.Composer.Valid {
		t.Errorf("album/year/composer = %+v/%+v/%+v, want NULL because PUT replaces everything", sent.Album, sent.Year, sent.Composer)
	}
}

func TestUpdate_SentFieldsAreSaved(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "draft"}, nil)
	var sent db.UpdateSongParams
	expectUpdateEcho(querier, &sent)
	req := validRequest()
	req.Album = strPtr("Album Uji")
	req.Year = int16Ptr(2020)

	_, err := svc.Update(context.Background(), 7, req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.Album.String != "Album Uji" || !sent.Year.Valid || sent.Year.Int16 != 2020 {
		t.Errorf("album/year = %+v/%+v, want Album Uji and 2020", sent.Album, sent.Year)
	}
}

func TestUpdate_MediaLinksDefaultToEmptyObjectWhenNotSent(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "draft"}, nil)
	var sent db.UpdateSongParams
	expectUpdateEcho(querier, &sent)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if string(sent.MediaLinks) != `{}` {
		t.Errorf("media_links = %s, want {}", sent.MediaLinks)
	}
}

func TestUpdate_UniqueViolationBecomesSlugTaken(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "old-slug", Status: "draft"}, nil)
	querier.EXPECT().UpdateSong(gomock.Any(), gomock.Any()).Return(db.Song{}, &pgconn.PgError{Code: "23505"})

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, song.ErrSlugTaken) {
		t.Errorf("err = %v, want ErrSlugTaken", err)
	}
}

func TestUpdate_SongDeletedBetweenGetAndUpdateIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "draft"}, nil)
	querier.EXPECT().UpdateSong(gomock.Any(), gomock.Any()).Return(db.Song{}, pgx.ErrNoRows)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdate_OtherDatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	dbErr := errors.New("connection lost")
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Slug: "izayoi", Status: "draft"}, nil)
	querier.EXPECT().UpdateSong(gomock.Any(), gomock.Any()).Return(db.Song{}, dbErr)

	_, err := svc.Update(context.Background(), 7, validRequest())

	if !errors.Is(err, dbErr) || errors.Is(err, song.ErrSlugTaken) || errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want it to wrap %v only", err, dbErr)
	}
}

func TestUpdateLyrics_SendsLyricsAndFootnotesAsJSON(t *testing.T) {
	svc, querier := newService(t)
	var sent db.UpdateSongLyricsParams
	querier.EXPECT().UpdateSongLyrics(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.UpdateSongLyricsParams) (db.Song, error) {
			sent = arg
			return db.Song{ID: arg.ID, Lyrics: arg.Lyrics, Footnotes: arg.Footnotes}, nil
		})
	doc := fixture.Doc(fixture.TextStanza("あ[^1]", "a", "uji"))
	req := song.LyricsRequest{Lyrics: &doc, Footnotes: []lyrics.Footnote{{ID: 1, Text: "catatan"}}}

	_, err := svc.UpdateLyrics(context.Background(), 7, req)

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if sent.ID != 7 {
		t.Errorf("id = %d, want 7", sent.ID)
	}
	wantLyrics := `{"schemaVersion":1,"stanzas":[{"lines":[{"ja":"あ[^1]","romaji":"a"}],"translations":[{"span":1,"text":"uji"}]}]}`
	if string(sent.Lyrics) != wantLyrics {
		t.Errorf("lyrics = %s, want %s", sent.Lyrics, wantLyrics)
	}
	if string(sent.Footnotes) != `[{"id":1,"text":"catatan"}]` {
		t.Errorf("footnotes = %s, want the sent footnote", sent.Footnotes)
	}
}

func TestUpdateLyrics_NotSentBecomesEmptyDefaults(t *testing.T) {
	svc, querier := newService(t)
	var sent db.UpdateSongLyricsParams
	querier.EXPECT().UpdateSongLyrics(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.UpdateSongLyricsParams) (db.Song, error) {
			sent = arg
			return db.Song{ID: arg.ID}, nil
		})

	_, err := svc.UpdateLyrics(context.Background(), 7, song.LyricsRequest{})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if string(sent.Lyrics) != `{"schemaVersion":1,"stanzas":[]}` || string(sent.Footnotes) != `[]` {
		t.Errorf("lyrics/footnotes = %s/%s, want an empty document and an empty list", sent.Lyrics, sent.Footnotes)
	}
}

func TestUpdateLyrics_ReturnsTheSavedRowWithEmptyWarnings(t *testing.T) {
	svc, querier := newService(t)
	updatedAt := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	querier.EXPECT().UpdateSongLyrics(gomock.Any(), gomock.Any()).Return(db.Song{
		ID: 7, Lyrics: json.RawMessage(`{"schemaVersion":1,"stanzas":[]}`), Footnotes: json.RawMessage(`[]`), UpdatedAt: updatedAt,
	}, nil)

	got, err := svc.UpdateLyrics(context.Background(), 7, song.LyricsRequest{})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.ID != 7 || !got.UpdatedAt.Equal(updatedAt) || got.Warnings == nil || len(got.Warnings) != 0 {
		t.Errorf("got %+v, want the saved row with an empty non-nil warnings list", got)
	}
}

func TestUpdateLyrics_NoRowsIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().UpdateSongLyrics(gomock.Any(), gomock.Any()).Return(db.Song{}, pgx.ErrNoRows)

	_, err := svc.UpdateLyrics(context.Background(), 7, song.LyricsRequest{})

	if !errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateLyrics_DatabaseErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().UpdateSongLyrics(gomock.Any(), gomock.Any()).Return(db.Song{}, boom)

	_, err := svc.UpdateLyrics(context.Background(), 7, song.LyricsRequest{})

	if !errors.Is(err, boom) || errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want the database error wrapped and not ErrNotFound", err)
	}
}

func TestLyricsResponseWithWarnings_KeepsEmptyListWhenNilIsGiven(t *testing.T) {
	got := song.LyricsResponse{Warnings: []lyrics.Issue{}}.WithWarnings(nil)

	if got.Warnings == nil || len(got.Warnings) != 0 {
		t.Errorf("warnings = %#v, want an empty non-nil list", got.Warnings)
	}
}

func TestLyricsResponseWithWarnings_SetsTheGivenWarnings(t *testing.T) {
	got := song.LyricsResponse{Warnings: []lyrics.Issue{}}.WithWarnings([]lyrics.Issue{{Path: "footnotes[0]"}})

	if len(got.Warnings) != 1 || got.Warnings[0].Path != "footnotes[0]" {
		t.Errorf("warnings = %#v, want the given warning", got.Warnings)
	}
}

func TestDelete_DeletedRowIsSuccess(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftSong(gomock.Any(), int64(7)).Return(int64(1), nil)

	err := svc.Delete(context.Background(), 7)

	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestDelete_DeletedRowDoesNotLookTheSongUp(t *testing.T) {
	svc, querier := newService(t)
	// NO GetSongByID EXPECTATION, THE MOCK FAILS THE TEST IF IT IS CALLED
	querier.EXPECT().DeleteDraftSong(gomock.Any(), gomock.Any()).Return(int64(1), nil)

	_ = svc.Delete(context.Background(), 7)
}

func TestDelete_NothingDeletedAndNoSongIsNotFound(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftSong(gomock.Any(), int64(7)).Return(int64(0), nil)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{}, pgx.ErrNoRows)

	err := svc.Delete(context.Background(), 7)

	if !errors.Is(err, song.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDelete_NothingDeletedAndSongExistsIsPublished(t *testing.T) {
	svc, querier := newService(t)
	querier.EXPECT().DeleteDraftSong(gomock.Any(), int64(7)).Return(int64(0), nil)
	querier.EXPECT().GetSongByID(gomock.Any(), int64(7)).Return(db.Song{ID: 7, Status: "published"}, nil)

	err := svc.Delete(context.Background(), 7)

	if !errors.Is(err, song.ErrPublished) {
		t.Errorf("err = %v, want ErrPublished", err)
	}
}

func TestDelete_DeleteErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().DeleteDraftSong(gomock.Any(), gomock.Any()).Return(int64(0), boom)

	err := svc.Delete(context.Background(), 7)

	if !errors.Is(err, boom) || errors.Is(err, song.ErrNotFound) || errors.Is(err, song.ErrPublished) {
		t.Errorf("err = %v, want the database error wrapped and neither ErrNotFound nor ErrPublished", err)
	}
}

func TestDelete_LookupErrorIsWrapped(t *testing.T) {
	svc, querier := newService(t)
	boom := errors.New("connection lost")
	querier.EXPECT().DeleteDraftSong(gomock.Any(), gomock.Any()).Return(int64(0), nil)
	querier.EXPECT().GetSongByID(gomock.Any(), gomock.Any()).Return(db.Song{}, boom)

	err := svc.Delete(context.Background(), 7)

	if !errors.Is(err, boom) || errors.Is(err, song.ErrNotFound) || errors.Is(err, song.ErrPublished) {
		t.Errorf("err = %v, want the database error wrapped and neither ErrNotFound nor ErrPublished", err)
	}
}

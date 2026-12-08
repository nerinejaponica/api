package dbx_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
)

var (
	errMissing = errors.New("missing")
	errTaken   = errors.New("taken")
)

func TestFound_NoErrorIsNil(t *testing.T) {
	if err := dbx.Found("get song", nil, errMissing); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestFound_NoRowsIsNotFound(t *testing.T) {
	err := dbx.Found("get song", pgx.ErrNoRows, errMissing)

	if !errors.Is(err, errMissing) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestFound_OtherErrorIsWrappedWithOperation(t *testing.T) {
	boom := errors.New("boom")

	err := dbx.Found("get song", boom, errMissing)

	if !errors.Is(err, boom) || err.Error() != "get song: boom" {
		t.Errorf("err = %v, want get song: boom", err)
	}
}

func TestFound_NoRowsWithoutNotFoundErrorIsKept(t *testing.T) {
	err := dbx.Found("create song", pgx.ErrNoRows, nil)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("err = %v, want the no rows error kept", err)
	}
}

func TestSaved_NoErrorIsNil(t *testing.T) {
	if err := dbx.Saved("create song", nil, errMissing, errTaken); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestSaved_UniqueViolationIsTaken(t *testing.T) {
	err := dbx.Saved("create song", &pgconn.PgError{Code: "23505"}, errMissing, errTaken)

	if !errors.Is(err, errTaken) {
		t.Errorf("err = %v, want taken", err)
	}
}

func TestSaved_NoRowsIsNotFound(t *testing.T) {
	err := dbx.Saved("update song", pgx.ErrNoRows, errMissing, errTaken)

	if !errors.Is(err, errMissing) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestSaved_OtherErrorIsWrappedWithOperation(t *testing.T) {
	boom := errors.New("boom")

	err := dbx.Saved("update song", boom, errMissing, errTaken)

	if !errors.Is(err, boom) || err.Error() != "update song: boom" {
		t.Errorf("err = %v, want update song: boom", err)
	}
}

func TestKeyset_FirstPageAsksOneExtraRowWithoutCursor(t *testing.T) {
	size, publishedAt, id := dbx.Keyset(httpx.Page{Limit: 20})

	if size != 21 || publishedAt != nil || id.Valid {
		t.Errorf("got %d, %v, %+v, want 21, nil and a null id", size, publishedAt, id)
	}
}

func TestKeyset_CursorIsCarriedOver(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	size, publishedAt, id := dbx.Keyset(httpx.Page{Limit: 5, Cursor: &httpx.Cursor{PublishedAt: &at, ID: 9}})

	if size != 6 || publishedAt == nil || !publishedAt.Equal(at) || !id.Valid || id.Int64 != 9 {
		t.Errorf("got %d, %v, %+v, want 6, %v and id 9", size, publishedAt, id, at)
	}
}

func TestKeyset_DraftCursorHasNoPublishedTime(t *testing.T) {
	_, publishedAt, id := dbx.Keyset(httpx.Page{Limit: 5, Cursor: &httpx.Cursor{ID: 3}})

	if publishedAt != nil || !id.Valid || id.Int64 != 3 {
		t.Errorf("got %v, %+v, want nil time and id 3", publishedAt, id)
	}
}

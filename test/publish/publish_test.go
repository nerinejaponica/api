package publish_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/publish"
)

var (
	errNotFound  = errors.New("not found")
	errPublished = errors.New("published")
)

func TestAt_NewPublishedRowGetsNow(t *testing.T) {
	before := time.Now().UTC()

	got := publish.At(nil, constant.StatusPublished)

	if got == nil || got.Before(before) {
		t.Errorf("got %v, want a time not before %v", got, before)
	}
}

func TestAt_NewDraftRowHasNoTime(t *testing.T) {
	got := publish.At(nil, constant.StatusDraft)

	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

func TestAt_PublishedRowKeepsFirstTime(t *testing.T) {
	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	got := publish.At(&first, constant.StatusPublished)

	if got == nil || !got.Equal(first) {
		t.Errorf("got %v, want %v", got, first)
	}
}

func TestAt_UnpublishedRowKeepsFirstTime(t *testing.T) {
	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	got := publish.At(&first, constant.StatusDraft)

	if got == nil || !got.Equal(first) {
		t.Errorf("got %v, want %v", got, first)
	}
}

func TestSlugLocked_NeverPublishedCanChange(t *testing.T) {
	if publish.SlugLocked(nil, "a", "b") {
		t.Error("locked = true, want false for a row never published")
	}
}

func TestSlugLocked_PublishedCannotChange(t *testing.T) {
	first := time.Now()

	if !publish.SlugLocked(&first, "a", "b") {
		t.Error("locked = false, want true for a published row with a new slug")
	}
}

func TestSlugLocked_PublishedSameSlugIsAllowed(t *testing.T) {
	first := time.Now()

	if publish.SlugLocked(&first, "a", "a") {
		t.Error("locked = true, want false when the slug is the same")
	}
}

func deleted(n int64, err error) func(context.Context, int64) (int64, error) {
	return func(context.Context, int64) (int64, error) { return n, err }
}

func found(err error) func(context.Context, int64) (string, error) {
	return func(context.Context, int64) (string, error) { return "", err }
}

func TestDeleteDraft_DeletedRowIsDone(t *testing.T) {
	err := publish.DeleteDraft(context.Background(), 1, "song", deleted(1, nil), found(nil), errNotFound, errPublished)

	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestDeleteDraft_DeleteErrorIsWrapped(t *testing.T) {
	boom := errors.New("boom")

	err := publish.DeleteDraft(context.Background(), 1, "song", deleted(0, boom), found(nil), errNotFound, errPublished)

	if !errors.Is(err, boom) || err.Error() != "delete song: boom" {
		t.Errorf("err = %v, want wrapped boom", err)
	}
}

func TestDeleteDraft_MissingRowIsNotFound(t *testing.T) {
	err := publish.DeleteDraft(context.Background(), 1, "song", deleted(0, nil), found(pgx.ErrNoRows), errNotFound, errPublished)

	if !errors.Is(err, errNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
}

func TestDeleteDraft_ExistingRowIsPublished(t *testing.T) {
	err := publish.DeleteDraft(context.Background(), 1, "song", deleted(0, nil), found(nil), errNotFound, errPublished)

	if !errors.Is(err, errPublished) {
		t.Errorf("err = %v, want published", err)
	}
}

func TestDeleteDraft_LookupErrorIsWrapped(t *testing.T) {
	boom := errors.New("boom")

	err := publish.DeleteDraft(context.Background(), 1, "song", deleted(0, nil), found(boom), errNotFound, errPublished)

	if !errors.Is(err, boom) || err.Error() != "get song after delete: boom" {
		t.Errorf("err = %v, want wrapped boom", err)
	}
}

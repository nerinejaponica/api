package validate_test

import (
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/validate"
)

func strPtr(s string) *string { return &s }

func TestTrimmedOrNil_NilStaysNil(t *testing.T) {
	if got := validate.TrimmedOrNil(nil); got != nil {
		t.Errorf("got %q, want nil", *got)
	}
}

func TestTrimmedOrNil_EmptyAfterTrimBecomesNil(t *testing.T) {
	if got := validate.TrimmedOrNil(strPtr("  \n ")); got != nil {
		t.Errorf("got %q, want nil", *got)
	}
}

func TestTrimmedOrNil_TrimsSurroundingSpace(t *testing.T) {
	got := validate.TrimmedOrNil(strPtr("  太宰治 "))

	if got == nil || *got != "太宰治" {
		t.Errorf("got %v, want 太宰治", got)
	}
}

func TestCheckLen_NilValueAddsNoError(t *testing.T) {
	errs := map[string]string{}

	validate.CheckLen(errs, "album", nil, 5)

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestCheckLen_CountsCharactersNotBytes(t *testing.T) {
	errs := map[string]string{}

	validate.CheckLen(errs, "title", strPtr(strings.Repeat("あ", 5)), 5)
	if len(errs) != 0 {
		t.Fatalf("5 characters: errs = %v, want none", errs)
	}
	validate.CheckLen(errs, "title", strPtr(strings.Repeat("あ", 6)), 5)

	if errs["title"] == "" {
		t.Error("6 characters: want an error for title")
	}
}

func TestCheckLen_KeepsTheFirstErrorOfAField(t *testing.T) {
	errs := map[string]string{"title": "wajib diisi"}

	validate.CheckLen(errs, "title", strPtr("too long"), 3)

	if errs["title"] != "wajib diisi" {
		t.Errorf("errs = %v, want the first error kept", errs)
	}
}

func TestSlug_ValidSlugAddsNoError(t *testing.T) {
	errs := map[string]string{}

	validate.Slug(errs, "ningen-shikkaku")

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestSlug_InvalidSlugAddsErrorForSlugField(t *testing.T) {
	errs := map[string]string{}

	validate.Slug(errs, "Bad Slug")

	if errs["slug"] == "" {
		t.Errorf("errs = %v, want an error for slug", errs)
	}
}

func TestRequiredText_EmptyAddsRequiredError(t *testing.T) {
	errs := map[string]string{}

	validate.RequiredText(errs, "title_ja", "", 200)

	if errs["title_ja"] != "wajib diisi" {
		t.Errorf("errs = %v, want the required error", errs)
	}
}

func TestRequiredText_TooLongAddsLengthError(t *testing.T) {
	errs := map[string]string{}

	validate.RequiredText(errs, "title_ja", strings.Repeat("あ", 201), 200)

	if errs["title_ja"] == "" || errs["title_ja"] == "wajib diisi" {
		t.Errorf("errs = %v, want the length error", errs)
	}
}

func TestRequiredText_ValidTextAddsNoError(t *testing.T) {
	errs := map[string]string{}

	validate.RequiredText(errs, "title_ja", strings.Repeat("あ", 200), 200)

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestStatus_DraftAndPublishedAreAccepted(t *testing.T) {
	for _, status := range []string{"draft", "published"} {
		errs := map[string]string{}

		validate.Status(errs, status)

		if len(errs) != 0 {
			t.Errorf("%s: errs = %v, want none", status, errs)
		}
	}
}

func TestStatus_OtherValuesAddErrorForStatusField(t *testing.T) {
	for _, status := range []string{"", "archived", "Draft"} {
		errs := map[string]string{}

		validate.Status(errs, status)

		if errs["status"] == "" {
			t.Errorf("%q: errs = %v, want an error for status", status, errs)
		}
	}
}

func TestIDs_NotSentIsRequired(t *testing.T) {
	errs := map[string]string{}

	validate.IDs(errs, "tag_ids", nil, 5)

	if errs["tag_ids"] != constant.MsgFieldRequired {
		t.Errorf("errs = %v, want required", errs)
	}
}

func TestIDs_EmptyListIsValid(t *testing.T) {
	errs := map[string]string{}

	validate.IDs(errs, "tag_ids", []int64{}, 5)

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestIDs_ValidListAddsNoError(t *testing.T) {
	errs := map[string]string{}

	validate.IDs(errs, "tag_ids", []int64{3, 1, 2}, 3)

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestIDs_TooManyItemsAreRejected(t *testing.T) {
	errs := map[string]string{}

	validate.IDs(errs, "tag_ids", []int64{1, 2, 3}, 2)

	if errs["tag_ids"] != "maksimal 2 item" {
		t.Errorf("errs = %v, want max items", errs)
	}
}

func TestIDs_IDBelowOneIsRejected(t *testing.T) {
	for _, id := range []int64{0, -4} {
		errs := map[string]string{}

		validate.IDs(errs, "tag_ids", []int64{1, id}, 5)

		if errs["tag_ids"] != constant.MsgIDInvalid {
			t.Errorf("id %d: errs = %v, want invalid id", id, errs)
		}
	}
}

func TestIDs_RepeatedIDIsRejected(t *testing.T) {
	errs := map[string]string{}

	validate.IDs(errs, "tag_ids", []int64{4, 2, 4}, 5)

	if errs["tag_ids"] != constant.MsgIDDuplicate {
		t.Errorf("errs = %v, want duplicate id", errs)
	}
}

func TestStorageURL_EmptyBaseAcceptsAnyURL(t *testing.T) {
	errs := map[string]string{}

	validate.StorageURL(errs, "cover_url", strPtr("https://x.test/a.jpg"), "")

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestStorageURL_NilValueAddsNoError(t *testing.T) {
	errs := map[string]string{}

	validate.StorageURL(errs, "cover_url", nil, "https://pub.r2.dev")

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestStorageURL_FileUnderBaseAddsNoError(t *testing.T) {
	errs := map[string]string{}

	validate.StorageURL(errs, "cover_url", strPtr("https://pub.r2.dev/songs/2026/a.jpg"), "https://pub.r2.dev")

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestStorageURL_OtherHostAddsError(t *testing.T) {
	errs := map[string]string{}

	validate.StorageURL(errs, "cover_url", strPtr("https://x.test/a.jpg"), "https://pub.r2.dev")

	if errs["cover_url"] != constant.MsgCoverURLStorage {
		t.Errorf("errs = %v, want the storage message", errs)
	}
}

func TestStorageURL_HostThatOnlyStartsWithBaseAddsError(t *testing.T) {
	errs := map[string]string{}

	validate.StorageURL(errs, "cover_url", strPtr("https://pub.r2.dev.evil.test/a.jpg"), "https://pub.r2.dev")

	if errs["cover_url"] != constant.MsgCoverURLStorage {
		t.Errorf("errs = %v, want the storage message", errs)
	}
}

func TestStorageURL_BaseWithoutFileAddsError(t *testing.T) {
	errs := map[string]string{}

	validate.StorageURL(errs, "cover_url", strPtr("https://pub.r2.dev/"), "https://pub.r2.dev")

	if errs["cover_url"] != constant.MsgCoverURLStorage {
		t.Errorf("errs = %v, want the storage message", errs)
	}
}

func TestStorageURL_KeepsTheFirstErrorOfAField(t *testing.T) {
	errs := map[string]string{"cover_url": "maksimal 500 karakter"}

	validate.StorageURL(errs, "cover_url", strPtr("https://x.test/a.jpg"), "https://pub.r2.dev")

	if errs["cover_url"] != "maksimal 500 karakter" {
		t.Errorf("errs = %v, want the earlier error kept", errs)
	}
}

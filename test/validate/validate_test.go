package validate_test

import (
	"strings"
	"testing"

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

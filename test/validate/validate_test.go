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

package song_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/song"
)

// validRequest IS THE SMALLEST REQUEST THAT PASSES VALIDATION
func validRequest() song.SaveRequest {
	return song.SaveRequest{Slug: "izayoi", TitleJA: "十六夜", Status: song.StatusDraft}
}

func strPtr(s string) *string { return &s }

func int16Ptr(n int16) *int16 { return &n }

// assertFieldError CHECKS THAT VALIDATION REPORTED AN ERROR FOR ONE FIELD
func assertFieldError(t *testing.T, errs map[string]string, field string) {
	t.Helper()
	if errs[field] == "" {
		t.Errorf("errors = %v, want an error for %q", errs, field)
	}
}

// assertNoErrors CHECKS THAT VALIDATION FOUND NOTHING
func assertNoErrors(t *testing.T, errs map[string]string) {
	t.Helper()
	if len(errs) != 0 {
		t.Errorf("errors = %v, want none", errs)
	}
}

func TestNormalize_TrimsRequiredText(t *testing.T) {
	req := song.SaveRequest{Slug: "  izayoi ", TitleJA: " 十六夜  ", Status: " published "}

	req.Normalize()

	if req.Slug != "izayoi" || req.TitleJA != "十六夜" || req.Status != song.StatusPublished {
		t.Errorf("req = %+v, want slug, title and status trimmed", req)
	}
}

func TestNormalize_EmptyStatusStaysEmpty(t *testing.T) {
	req := song.SaveRequest{Slug: "izayoi", TitleJA: "十六夜", Status: "  "}

	req.Normalize()

	if req.Status != "" {
		t.Errorf("status = %q, want empty so that update can reject it", req.Status)
	}
}

func TestNormalize_TrimsOptionalText(t *testing.T) {
	req := validRequest()
	req.Album = strPtr("  Album  ")

	req.Normalize()

	if req.Album == nil || *req.Album != "Album" {
		t.Errorf("album = %v, want Album", req.Album)
	}
}

func TestNormalize_EmptyOptionalTextBecomesNil(t *testing.T) {
	req := validRequest()
	req.TitleRomaji = strPtr("   ")
	req.Composer = strPtr("")

	req.Normalize()

	if req.TitleRomaji != nil || req.Composer != nil {
		t.Errorf("title_romaji/composer = %v/%v, want nil", req.TitleRomaji, req.Composer)
	}
}

func TestNormalize_JSONNullMediaLinksBecomesNotSent(t *testing.T) {
	req := validRequest()
	req.MediaLinks = json.RawMessage(` null `)

	req.Normalize()

	if req.MediaLinks != nil {
		t.Errorf("media_links = %s, want nil", req.MediaLinks)
	}
}

func TestValidate_MinimalRequestIsValid(t *testing.T) {
	assertNoErrors(t, validRequest().Validate())
}

func TestValidate_FullRequestIsValid(t *testing.T) {
	req := validRequest()
	req.TitleRomaji = strPtr("Izayoi")
	req.TitleID = strPtr("Malam Keenam Belas")
	req.CoverURL = strPtr("https://example.com/cover.jpg")
	req.Year = int16Ptr(2020)
	req.Album = strPtr("Album")
	req.Description = strPtr("Deskripsi")
	req.Lyricist = strPtr("Penulis")
	req.Composer = strPtr("Komposer")
	req.MediaLinks = json.RawMessage(`{"youtube":"https://youtu.be/x"}`)

	assertNoErrors(t, req.Validate())
}

func TestValidate_SlugWithSpacesIsInvalid(t *testing.T) {
	req := validRequest()
	req.Slug = "Bad Slug"

	assertFieldError(t, req.Validate(), "slug")
}

func TestValidate_EmptySlugIsRequired(t *testing.T) {
	req := validRequest()
	req.Slug = ""

	assertFieldError(t, req.Validate(), "slug")
}

func TestValidate_EmptyTitleIsRequired(t *testing.T) {
	req := validRequest()
	req.TitleJA = ""

	assertFieldError(t, req.Validate(), "title_ja")
}

func TestValidate_TitleOf200JapaneseCharactersIsValid(t *testing.T) {
	req := validRequest()
	req.TitleJA = strings.Repeat("あ", 200)

	assertNoErrors(t, req.Validate())
}

func TestValidate_TitleOf201CharactersIsTooLong(t *testing.T) {
	req := validRequest()
	req.TitleJA = strings.Repeat("あ", 201)

	assertFieldError(t, req.Validate(), "title_ja")
}

func TestValidate_EmptyStatusIsInvalid(t *testing.T) {
	req := validRequest()
	req.Status = ""

	assertFieldError(t, req.Validate(), "status")
}

func TestValidate_UnknownStatusIsInvalid(t *testing.T) {
	req := validRequest()
	req.Status = "archived"

	assertFieldError(t, req.Validate(), "status")
}

func TestValidate_TooLongAlbumIsInvalid(t *testing.T) {
	req := validRequest()
	req.Album = strPtr(strings.Repeat("a", 201))

	assertFieldError(t, req.Validate(), "album")
}

func TestValidate_TooLongCoverURLIsInvalid(t *testing.T) {
	req := validRequest()
	req.CoverURL = strPtr(strings.Repeat("a", 501))

	assertFieldError(t, req.Validate(), "cover_url")
}

func TestValidate_TooLongDescriptionIsInvalid(t *testing.T) {
	req := validRequest()
	req.Description = strPtr(strings.Repeat("a", 5001))

	assertFieldError(t, req.Validate(), "description")
}

func TestValidate_YearBoundsAreValid(t *testing.T) {
	low, high := validRequest(), validRequest()
	low.Year = int16Ptr(1900)
	high.Year = int16Ptr(2100)

	assertNoErrors(t, low.Validate())
	assertNoErrors(t, high.Validate())
}

func TestValidate_YearBelowRangeIsInvalid(t *testing.T) {
	req := validRequest()
	req.Year = int16Ptr(1899)

	assertFieldError(t, req.Validate(), "year")
}

func TestValidate_YearAboveRangeIsInvalid(t *testing.T) {
	req := validRequest()
	req.Year = int16Ptr(2101)

	assertFieldError(t, req.Validate(), "year")
}

func TestValidate_MediaLinksArrayIsInvalid(t *testing.T) {
	req := validRequest()
	req.MediaLinks = json.RawMessage(`[1, 2]`)

	assertFieldError(t, req.Validate(), "media_links")
}

func TestValidate_MediaLinksBareStringIsInvalid(t *testing.T) {
	req := validRequest()
	req.MediaLinks = json.RawMessage(`"https://youtu.be/x"`)

	assertFieldError(t, req.Validate(), "media_links")
}

func TestValidate_EveryBrokenFieldIsReported(t *testing.T) {
	req := song.SaveRequest{Slug: "Bad Slug", TitleJA: "", Status: "x", Year: int16Ptr(1800)}

	errs := req.Validate()

	for _, field := range []string{"slug", "title_ja", "status", "year"} {
		assertFieldError(t, errs, field)
	}
}

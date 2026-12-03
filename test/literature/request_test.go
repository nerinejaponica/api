package literature_test

import (
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/literature"
)

// validRequest RETURNS A REQUEST THAT PASSES VALIDATION
func validRequest() literature.SaveRequest {
	return literature.SaveRequest{Slug: "ningen-shikkaku", TitleJA: "人間失格", Status: "draft"}
}

func strPtr(s string) *string { return &s }

func int16Ptr(n int16) *int16 { return &n }

func TestNormalize_TrimsRequiredText(t *testing.T) {
	req := literature.SaveRequest{Slug: "  ningen-shikkaku ", TitleJA: " 人間失格 ", Status: " draft "}

	req.Normalize()

	if req.Slug != "ningen-shikkaku" || req.TitleJA != "人間失格" || req.Status != "draft" {
		t.Errorf("got %q/%q/%q, want trimmed values", req.Slug, req.TitleJA, req.Status)
	}
}

func TestNormalize_EmptyOptionalTextBecomesNil(t *testing.T) {
	req := validRequest()
	req.TitleID = strPtr("   ")
	req.OriginalAuthor = strPtr("")
	req.AozoraURL = strPtr(" https://www.aozora.gr.jp/ ")

	req.Normalize()

	if req.TitleID != nil || req.OriginalAuthor != nil {
		t.Errorf("title_id/author = %v/%v, want nil", req.TitleID, req.OriginalAuthor)
	}
	if req.AozoraURL == nil || *req.AozoraURL != "https://www.aozora.gr.jp/" {
		t.Errorf("aozora_url = %v, want trimmed value", req.AozoraURL)
	}
}

func TestNormalize_KeepsBodyAsItIs(t *testing.T) {
	req := validRequest()
	req.Body = "\n　恥の多い生涯を送って来ました。\n"

	req.Normalize()

	if req.Body != "\n　恥の多い生涯を送って来ました。\n" {
		t.Errorf("body = %q, want it untouched", req.Body)
	}
}

func TestNormalize_NilFootnotesBecomeEmptyList(t *testing.T) {
	req := validRequest()

	req.Normalize()

	if req.Footnotes == nil || len(req.Footnotes) != 0 {
		t.Errorf("footnotes = %#v, want empty non-nil list", req.Footnotes)
	}
}

func TestNormalize_TrimsFootnoteText(t *testing.T) {
	req := validRequest()
	req.Footnotes = []literature.Footnote{{ID: 1, Text: "  catatan  "}}

	req.Normalize()

	if req.Footnotes[0].Text != "catatan" {
		t.Errorf("footnote text = %q, want trimmed", req.Footnotes[0].Text)
	}
}

func TestValidate_ValidRequestHasNoErrors(t *testing.T) {
	req := validRequest()
	req.Year = int16Ptr(1948)
	req.Footnotes = []literature.Footnote{{ID: 1, Text: "catatan"}, {ID: 2, Text: "lagi"}}

	errs := req.Validate()

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestValidate_EmptyBodyIsAllowedForDraft(t *testing.T) {
	req := validRequest()
	req.Body = ""

	if errs := req.Validate(); len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
}

func TestValidate_SlugRules(t *testing.T) {
	req := validRequest()
	req.Slug = "Bad Slug"

	errs := req.Validate()

	if errs["slug"] == "" {
		t.Errorf("errs = %v, want an error for slug", errs)
	}
}

func TestValidate_TitleRequired(t *testing.T) {
	req := validRequest()
	req.TitleJA = ""

	errs := req.Validate()

	if errs["title_ja"] == "" {
		t.Errorf("errs = %v, want an error for title_ja", errs)
	}
}

func TestValidate_TitleLengthCountsCharactersNotBytes(t *testing.T) {
	req := validRequest()
	req.TitleJA = strings.Repeat("あ", 200)
	if errs := req.Validate(); errs["title_ja"] != "" {
		t.Errorf("200 characters: errs = %v, want none", errs)
	}

	req.TitleJA = strings.Repeat("あ", 201)
	if errs := req.Validate(); errs["title_ja"] == "" {
		t.Error("201 characters: want an error for title_ja")
	}
}

func TestValidate_StatusMustBeDraftOrPublished(t *testing.T) {
	req := validRequest()
	req.Status = "archived"

	errs := req.Validate()

	if errs["status"] == "" {
		t.Errorf("errs = %v, want an error for status", errs)
	}
}

func TestValidate_EmptyStatusIsInvalid(t *testing.T) {
	req := validRequest()
	req.Status = ""

	errs := req.Validate()

	if errs["status"] == "" {
		t.Errorf("errs = %v, want an error for status", errs)
	}
}

func TestValidate_YearRange(t *testing.T) {
	req := validRequest()

	req.Year = int16Ptr(999)
	if errs := req.Validate(); errs["year"] == "" {
		t.Error("year 999: want an error")
	}
	req.Year = int16Ptr(2101)
	if errs := req.Validate(); errs["year"] == "" {
		t.Error("year 2101: want an error")
	}
	req.Year = int16Ptr(1000)
	if errs := req.Validate(); errs["year"] != "" {
		t.Errorf("year 1000: errs = %v, want none", errs)
	}
	req.Year = int16Ptr(2100)
	if errs := req.Validate(); errs["year"] != "" {
		t.Errorf("year 2100: errs = %v, want none", errs)
	}
}

func TestValidate_OptionalTextLengths(t *testing.T) {
	req := validRequest()
	req.TitleID = strPtr(strings.Repeat("a", 201))
	req.OriginalAuthor = strPtr(strings.Repeat("a", 201))
	req.AozoraURL = strPtr(strings.Repeat("a", 501))
	req.CoverURL = strPtr(strings.Repeat("a", 501))

	errs := req.Validate()

	for _, field := range []string{"title_id", "original_author", "aozora_url", "cover_url"} {
		if errs[field] == "" {
			t.Errorf("errs = %v, want an error for %s", errs, field)
		}
	}
}

func TestValidate_FootnoteIDMustBePositive(t *testing.T) {
	req := validRequest()
	req.Footnotes = []literature.Footnote{{ID: 0, Text: "catatan"}, {ID: -1, Text: "catatan"}}

	errs := req.Validate()

	if errs["footnotes[0].id"] == "" || errs["footnotes[1].id"] == "" {
		t.Errorf("errs = %v, want errors for footnotes[0].id and footnotes[1].id", errs)
	}
}

func TestValidate_FootnoteIDMustBeUnique(t *testing.T) {
	req := validRequest()
	req.Footnotes = []literature.Footnote{{ID: 1, Text: "a"}, {ID: 1, Text: "b"}}

	errs := req.Validate()

	if errs["footnotes[0].id"] != "" || errs["footnotes[1].id"] == "" {
		t.Errorf("errs = %v, want an error only on the second footnote", errs)
	}
}

func TestValidate_RepeatedInvalidFootnoteIDStaysInvalidNotDuplicate(t *testing.T) {
	req := validRequest()
	req.Footnotes = []literature.Footnote{{ID: 0, Text: "a"}, {ID: 0, Text: "b"}}

	errs := req.Validate()

	want := constant.MsgFootnoteIDInvalid
	if errs["footnotes[0].id"] != want || errs["footnotes[1].id"] != want {
		t.Errorf("errs = %v, want %q on both footnotes", errs, want)
	}
}

func TestValidate_FootnoteTextRequired(t *testing.T) {
	req := validRequest()
	req.Footnotes = []literature.Footnote{{ID: 1, Text: ""}}

	errs := req.Validate()

	if errs["footnotes[0].text"] == "" {
		t.Errorf("errs = %v, want an error for footnotes[0].text", errs)
	}
}

func TestValidate_FootnoteTextLength(t *testing.T) {
	req := validRequest()
	req.Footnotes = []literature.Footnote{{ID: 1, Text: strings.Repeat("あ", 2001)}}

	errs := req.Validate()

	if errs["footnotes[0].text"] == "" {
		t.Errorf("errs = %v, want an error for footnotes[0].text", errs)
	}
}

func TestValidate_ReportsAllErrorsAtOnce(t *testing.T) {
	req := literature.SaveRequest{Slug: "", TitleJA: "", Status: "x"}

	errs := req.Validate()

	if len(errs) != 3 {
		t.Errorf("errs = %v, want errors for slug, title_ja and status", errs)
	}
}

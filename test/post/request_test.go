package post_test

import (
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/post"
)

func validRequest() post.SaveRequest {
	return post.SaveRequest{Slug: "belajar-keigo", Title: "Belajar Keigo", Status: "draft"}
}

func strPtr(s string) *string { return &s }

func TestNormalize_TrimsRequiredText(t *testing.T) {
	req := post.SaveRequest{Slug: "  belajar-keigo ", Title: "  Belajar Keigo ", Status: " draft "}

	req.Normalize()

	if req.Slug != "belajar-keigo" || req.Title != "Belajar Keigo" || req.Status != "draft" {
		t.Errorf("got %+v, want trimmed slug, title and status", req)
	}
}

func TestNormalize_EmptyOptionalTextBecomesNil(t *testing.T) {
	req := post.SaveRequest{Excerpt: strPtr("   "), CoverURL: strPtr("")}

	req.Normalize()

	if req.Excerpt != nil || req.CoverURL != nil {
		t.Errorf("excerpt/cover_url = %v/%v, want nil", req.Excerpt, req.CoverURL)
	}
}

func TestNormalize_TrimsOptionalText(t *testing.T) {
	req := post.SaveRequest{Excerpt: strPtr("  ringkasan "), CoverURL: strPtr(" https://x.test/a.jpg ")}

	req.Normalize()

	if *req.Excerpt != "ringkasan" || *req.CoverURL != "https://x.test/a.jpg" {
		t.Errorf("excerpt/cover_url = %q/%q, want trimmed", *req.Excerpt, *req.CoverURL)
	}
}

func TestNormalize_KeepsBodyAsItIs(t *testing.T) {
	req := post.SaveRequest{Body: "  baris 1\n\n  baris 2\n"}

	req.Normalize()

	if req.Body != "  baris 1\n\n  baris 2\n" {
		t.Errorf("body = %q, want it untouched", req.Body)
	}
}

func TestValidate_ValidRequestHasNoErrors(t *testing.T) {
	errs := validRequest().Validate()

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
	req.Title = ""

	errs := req.Validate()

	if errs["title"] == "" {
		t.Errorf("errs = %v, want an error for title", errs)
	}
}

func TestValidate_TitleLengthCountsCharactersNotBytes(t *testing.T) {
	req := validRequest()
	req.Title = strings.Repeat("日", 200)
	if errs := req.Validate(); errs["title"] != "" {
		t.Errorf("errs = %v, want 200 characters accepted", errs)
	}

	req.Title = strings.Repeat("日", 201)

	if errs := req.Validate(); errs["title"] == "" {
		t.Errorf("errs = %v, want 201 characters refused", errs)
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

func TestValidate_OptionalTextLengths(t *testing.T) {
	req := validRequest()
	long := strings.Repeat("a", 501)
	req.Excerpt = &long
	req.CoverURL = &long

	errs := req.Validate()

	if errs["excerpt"] == "" || errs["cover_url"] == "" {
		t.Errorf("errs = %v, want errors for excerpt and cover_url", errs)
	}
}

func TestValidate_ReportsAllErrorsAtOnce(t *testing.T) {
	req := post.SaveRequest{Slug: "Bad Slug", Title: "", Status: "archived"}

	errs := req.Validate()

	if len(errs) != 3 {
		t.Errorf("errs = %v, want errors for slug, title and status", errs)
	}
}

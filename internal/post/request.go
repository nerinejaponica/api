package post

import (
	"strings"

	"github.com/nerinejaponica/api/internal/validate"
)

// SaveRequest IS THE BODY OF CREATE AND UPDATE, IT USES POINTERS FOR OPTIONAL COLUMNS, SO "NOT SENT" DIFFERS FROM AN EMPTY STRING
type SaveRequest struct {
	Slug     string  `json:"slug"`
	Title    string  `json:"title"`
	Excerpt  *string `json:"excerpt"`
	CoverURL *string `json:"cover_url"`
	Body     string  `json:"body"`
	Status   string  `json:"status"`
}

// DefaultStatus MAKES A NEW ROW A DRAFT WHEN NO STATUS IS SENT, AN UPDATE NEVER CALLS IT
func (req *SaveRequest) DefaultStatus() {
	if req.Status == "" {
		req.Status = StatusDraft
	}
}

func (req *SaveRequest) Normalize() {
	// TRIM WHITESPACE FROM REQUIRED TEXT, BODY IS KEPT AS IT IS BECAUSE LINE BREAKS AND INDENTS ARE PART OF THE TEXT
	req.Slug = strings.TrimSpace(req.Slug)
	req.Title = strings.TrimSpace(req.Title)
	req.Status = strings.TrimSpace(req.Status)
	// TRIM OPTIONAL TEXT AND TREAT EMPTY AS NOT SENT
	req.Excerpt = validate.TrimmedOrNil(req.Excerpt)
	req.CoverURL = validate.TrimmedOrNil(req.CoverURL)
}

func (req SaveRequest) Validate() map[string]string {
	// COLLECT ERROR PER FIELD
	errs := map[string]string{}
	// VALIDATE SLUG, TITLE AND STATUS
	validate.Slug(errs, req.Slug)
	validate.RequiredText(errs, "title", req.Title, titleMaxLen)
	validate.Status(errs, req.Status)
	// VALIDATE OPTIONAL TEXT LENGTH
	validate.CheckLen(errs, "excerpt", req.Excerpt, excerptMaxLen)
	validate.CheckLen(errs, "cover_url", req.CoverURL, urlMaxLen)
	return errs
}

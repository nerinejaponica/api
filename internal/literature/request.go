package literature

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/validate"
)

// Footnote IS A NOTE THAT THE BODY POINTS AT WITH [^id]
type Footnote struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// SaveRequest IS THE BODY OF CREATE AND UPDATE, IT USES POINTERS FOR OPTIONAL COLUMNS, SO "NOT SENT" DIFFERS FROM AN EMPTY STRING
type SaveRequest struct {
	Slug           string     `json:"slug"`
	TitleJA        string     `json:"title_ja"`
	TitleID        *string    `json:"title_id"`
	OriginalAuthor *string    `json:"original_author"`
	Year           *int16     `json:"year"`
	AozoraURL      *string    `json:"aozora_url"`
	CoverURL       *string    `json:"cover_url"`
	Body           string     `json:"body"`
	Footnotes      []Footnote `json:"footnotes"`
	Status         string     `json:"status"`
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
	req.TitleJA = strings.TrimSpace(req.TitleJA)
	req.Status = strings.TrimSpace(req.Status)
	// TRIM OPTIONAL TEXT AND TREAT EMPTY AS NOT SENT
	for _, field := range []**string{&req.TitleID, &req.OriginalAuthor, &req.AozoraURL, &req.CoverURL} {
		*field = validate.TrimmedOrNil(*field)
	}
	// NEVER STORE null WHERE THE SCHEMA EXPECTS A LIST
	if req.Footnotes == nil {
		req.Footnotes = []Footnote{}
	}
	// TRIM FOOTNOTE TEXT
	for i := range req.Footnotes {
		req.Footnotes[i].Text = strings.TrimSpace(req.Footnotes[i].Text)
	}
}

func (req SaveRequest) Validate() map[string]string {
	// COLLECT ERROR PER FIELD
	errs := map[string]string{}
	// VALIDATE SLUG, TITLE AND STATUS
	validate.Slug(errs, req.Slug)
	validate.RequiredText(errs, "title_ja", req.TitleJA, titleMaxLen)
	validate.Status(errs, req.Status)
	// VALIDATE OPTIONAL TEXT LENGTH
	validate.CheckLen(errs, "title_id", req.TitleID, titleMaxLen)
	validate.CheckLen(errs, "original_author", req.OriginalAuthor, authorMaxLen)
	validate.CheckLen(errs, "aozora_url", req.AozoraURL, urlMaxLen)
	validate.CheckLen(errs, "cover_url", req.CoverURL, urlMaxLen)
	// VALIDATE YEAR
	if req.Year != nil && (*req.Year < yearMin || *req.Year > yearMax) {
		errs["year"] = validate.MsgYearRange(yearMin, yearMax)
	}
	// VALIDATE FOOTNOTES
	req.validateFootnotes(errs)
	return errs
}

// validateFootnotes CHECKS EACH FOOTNOTE, ERRORS ARE KEYED BY POSITION LIKE footnotes[0].id
func (req SaveRequest) validateFootnotes(errs map[string]string) {
	seen := map[int]struct{}{}
	for i, footnote := range req.Footnotes {
		// ID MUST BE UNIQUE, THE BODY POINTS AT IT WITH [^id]
		if _, taken := seen[footnote.ID]; taken {
			errs[footnoteKey(i, "id")] = constant.MsgFootnoteIDDuplicate
		}
		// ID MUST BE POSITIVE, THIS ERROR WINS OVER DUPLICATE BECAUSE IT RUNS LAST
		if footnote.ID < 1 {
			errs[footnoteKey(i, "id")] = constant.MsgFootnoteIDInvalid
		}
		seen[footnote.ID] = struct{}{}
		// TEXT MUST NOT BE EMPTY
		if footnote.Text == "" {
			errs[footnoteKey(i, "text")] = constant.MsgFootnoteTextRequired
		}
		// TEXT LENGTH, KEEP THE REQUIRED ERROR WHEN EMPTY
		if _, taken := errs[footnoteKey(i, "text")]; !taken && utf8.RuneCountInString(footnote.Text) > footnoteMaxLen {
			errs[footnoteKey(i, "text")] = validate.MsgMaxLen(footnoteMaxLen)
		}
	}
}

func footnoteKey(index int, field string) string {
	return "footnotes[" + strconv.Itoa(index) + "]." + field
}

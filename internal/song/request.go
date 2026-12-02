package song

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/validate"
)

// SaveRequest IS THE BODY OF CREATE AND UPDATE, IT ONLY HOLDS SONG INFORMATION BECAUSE LYRICS HAVE THEIR OWN ENDPOINT, IT USES POINTERS FOR OPTIONAL COLUMNS, SO "NOT SENT" DIFFERS FROM AN EMPTY STRING
type SaveRequest struct {
	Slug        string          `json:"slug"`
	TitleJA     string          `json:"title_ja"`
	TitleRomaji *string         `json:"title_romaji"`
	TitleID     *string         `json:"title_id"`
	CoverURL    *string         `json:"cover_url"`
	Year        *int16          `json:"year"`
	Album       *string         `json:"album"`
	Description *string         `json:"description"`
	Lyricist    *string         `json:"lyricist"`
	Composer    *string         `json:"composer"`
	MediaLinks  json.RawMessage `json:"media_links"`
	Status      string          `json:"status"`
}

func (req *SaveRequest) Normalize() {
	// TRIM WHITESPACE FROM REQUIRED TEXT
	req.Slug = strings.TrimSpace(req.Slug)
	req.TitleJA = strings.TrimSpace(req.TitleJA)
	req.Status = strings.TrimSpace(req.Status)
	// TRIM OPTIONAL TEXT AND TREAT EMPTY AS NOT SENT
	for _, field := range []**string{
		&req.TitleRomaji, &req.TitleID, &req.CoverURL, &req.Album,
		&req.Description, &req.Lyricist, &req.Composer,
	} {
		*field = trimmedOrNil(*field)
	}
	// TREAT JSON null AS NOT SENT
	if bytes.Equal(bytes.TrimSpace(req.MediaLinks), []byte("null")) {
		req.MediaLinks = nil
	}
}

func (req SaveRequest) Validate() map[string]string {
	// COLLECT ERROR PER FIELD
	errs := map[string]string{}
	// VALIDATE SLUG
	if msg := validate.SlugError(req.Slug); msg != "" {
		errs["slug"] = msg
	}
	// VALIDATE TITLE
	if req.TitleJA == "" {
		errs["title_ja"] = constant.MsgFieldRequired
	}
	checkLen(errs, "title_ja", &req.TitleJA, titleMaxLen)
	// VALIDATE STATUS
	if req.Status != StatusDraft && req.Status != StatusPublished {
		errs["status"] = constant.MsgInvalidStatus
	}
	// VALIDATE OPTIONAL TEXT LENGTH
	checkLen(errs, "title_romaji", req.TitleRomaji, titleMaxLen)
	checkLen(errs, "title_id", req.TitleID, titleMaxLen)
	checkLen(errs, "album", req.Album, nameMaxLen)
	checkLen(errs, "lyricist", req.Lyricist, nameMaxLen)
	checkLen(errs, "composer", req.Composer, nameMaxLen)
	checkLen(errs, "cover_url", req.CoverURL, coverURLMaxLen)
	checkLen(errs, "description", req.Description, descriptionMaxLen)
	// VALIDATE YEAR
	if req.Year != nil && (*req.Year < yearMin || *req.Year > yearMax) {
		errs["year"] = validate.MsgYearRange(yearMin, yearMax)
	}
	// VALIDATE MEDIA LINKS
	if len(req.MediaLinks) > 0 && !isJSONObject(req.MediaLinks) {
		errs["media_links"] = constant.MsgMustBeJSONObject
	}
	return errs
}

func trimmedOrNil(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	// EMPTY AFTER TRIM MEANS NOT SENT
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func checkLen(errs map[string]string, field string, value *string, max int) {
	if value == nil || utf8.RuneCountInString(*value) <= max {
		return
	}
	// KEEP THE FIRST ERROR OF A FIELD
	if _, taken := errs[field]; !taken {
		errs[field] = validate.MsgMaxLen(max)
	}
}

func isJSONObject(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return json.Valid(trimmed) && len(trimmed) > 0 && trimmed[0] == '{'
}

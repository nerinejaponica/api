package song

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/lyrics"
	"github.com/nerinejaponica/api/internal/validate"
)

// SaveRequest IS THE BODY OF CREATE AND UPDATE, IT USES POINTERS FOR OPTIONAL COLUMNS, SO "NOT SENT" DIFFERS FROM AN EMPTY STRING
type SaveRequest struct {
	Slug        string            `json:"slug"`
	TitleJA     string            `json:"title_ja"`
	TitleRomaji *string           `json:"title_romaji"`
	TitleID     *string           `json:"title_id"`
	CoverURL    *string           `json:"cover_url"`
	Year        *int16            `json:"year"`
	Album       *string           `json:"album"`
	Description *string           `json:"description"`
	Lyricist    *string           `json:"lyricist"`
	Composer    *string           `json:"composer"`
	MediaLinks  json.RawMessage   `json:"media_links"`
	Lyrics      *lyrics.Document  `json:"lyrics"`
	Footnotes   []lyrics.Footnote `json:"footnotes"`
	Status      string            `json:"status"`
}

func (req *SaveRequest) Normalize() {
	// TRIM WHITESPACE FROM REQUIRED TEXT
	req.Slug = strings.TrimSpace(req.Slug)
	req.TitleJA = strings.TrimSpace(req.TitleJA)
	req.Status = strings.TrimSpace(req.Status)
	// USE DRAFT AS DEFAULT STATUS
	if req.Status == "" {
		req.Status = StatusDraft
	}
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

// ValidateLyrics CHECKS THE LYRICS DOCUMENT AND FOOTNOTES, WARNINGS DO NOT BLOCK SAVING
func (req SaveRequest) ValidateLyrics() lyrics.Result {
	return lyrics.Validate(req.LyricsDocument(), req.FootnoteList())
}

// LyricsDocument RETURNS THE SENT DOCUMENT, OR AN EMPTY ONE WHEN LYRICS ARE NOT SENT
func (req SaveRequest) LyricsDocument() lyrics.Document {
	doc := lyrics.Document{SchemaVersion: lyricsSchemaVersion}
	if req.Lyrics != nil {
		doc = *req.Lyrics
	}
	// NEVER STORE null WHERE THE SCHEMA EXPECTS A LIST
	if doc.Stanzas == nil {
		doc.Stanzas = []lyrics.Stanza{}
	}
	stanzas := make([]lyrics.Stanza, len(doc.Stanzas))
	for i, stanza := range doc.Stanzas {
		stanzas[i] = stanza
		if stanza.Lines == nil {
			stanzas[i].Lines = []lyrics.Line{}
		}
		if stanza.Translations == nil {
			stanzas[i].Translations = []lyrics.Translation{}
		}
	}
	doc.Stanzas = stanzas
	return doc
}

// FootnoteList RETURNS THE SENT FOOTNOTES, OR AN EMPTY LIST WHEN NOT SENT
func (req SaveRequest) FootnoteList() []lyrics.Footnote {
	if req.Footnotes == nil {
		return []lyrics.Footnote{}
	}
	return req.Footnotes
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

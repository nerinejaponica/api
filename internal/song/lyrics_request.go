package song

import (
	"github.com/nerinejaponica/api/internal/lyrics"
)

// LyricsRequest IS THE BODY OF THE LYRICS ENDPOINT, IT REPLACES BOTH LYRICS AND FOOTNOTES OF A SONG
type LyricsRequest struct {
	Lyrics    *lyrics.Document  `json:"lyrics"`
	Footnotes []lyrics.Footnote `json:"footnotes"`
}

// Validate CHECKS THE LYRICS DOCUMENT AND FOOTNOTES, WARNINGS DO NOT BLOCK SAVING
func (req LyricsRequest) Validate() lyrics.Result {
	return lyrics.Validate(req.Document(), req.FootnoteList())
}

// Document RETURNS THE SENT DOCUMENT, OR AN EMPTY ONE WHEN LYRICS ARE NOT SENT
func (req LyricsRequest) Document() lyrics.Document {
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
func (req LyricsRequest) FootnoteList() []lyrics.Footnote {
	if req.Footnotes == nil {
		return []lyrics.Footnote{}
	}
	return req.Footnotes
}

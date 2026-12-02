package song_test

import (
	"encoding/json"
	"testing"

	"github.com/nerinejaponica/api/internal/lyrics"
	"github.com/nerinejaponica/api/internal/song"
	"github.com/nerinejaponica/api/test/fixture"
)

func TestLyricsRequestDocument_NotSentGivesEmptyDocument(t *testing.T) {
	doc := song.LyricsRequest{}.Document()

	if doc.SchemaVersion != 1 || doc.Stanzas == nil || len(doc.Stanzas) != 0 {
		t.Errorf("doc = %+v, want schema version 1 and an empty non-nil stanza list", doc)
	}
}

func TestLyricsRequestDocument_MissingListsBecomeEmptyNotNull(t *testing.T) {
	req := song.LyricsRequest{Lyrics: &lyrics.Document{SchemaVersion: 1, Stanzas: []lyrics.Stanza{{}}}}

	raw, err := json.Marshal(req.Document())

	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if want := `{"schemaVersion":1,"stanzas":[{"lines":[],"translations":[]}]}`; string(raw) != want {
		t.Errorf("lyrics = %s, want %s", raw, want)
	}
}

func TestLyricsRequestDocument_KeepsTheSentContent(t *testing.T) {
	doc := fixture.Doc(fixture.Stanza(2, 2))
	req := song.LyricsRequest{Lyrics: &doc}

	got := req.Document()

	if len(got.Stanzas) != 1 || len(got.Stanzas[0].Lines) != 2 || got.Stanzas[0].Translations[0].Span != 2 {
		t.Errorf("doc = %+v, want the sent stanza unchanged", got)
	}
}

func TestLyricsRequestFootnoteList_NotSentIsEmptyNotNil(t *testing.T) {
	got := song.LyricsRequest{}.FootnoteList()

	if got == nil || len(got) != 0 {
		t.Errorf("footnotes = %#v, want an empty non-nil list", got)
	}
}

func TestLyricsRequestFootnoteList_KeepsTheSentFootnotes(t *testing.T) {
	req := song.LyricsRequest{Footnotes: []lyrics.Footnote{{ID: 1, Text: "catatan"}}}

	got := req.FootnoteList()

	if len(got) != 1 || got[0].ID != 1 || got[0].Text != "catatan" {
		t.Errorf("footnotes = %#v, want the sent footnote", got)
	}
}

func TestLyricsRequestValidate_NotSentIsValid(t *testing.T) {
	got := song.LyricsRequest{}.Validate()

	fixture.AssertIssues(t, got, nil, nil)
}

func TestLyricsRequestValidate_SpanMismatchIsError(t *testing.T) {
	doc := fixture.Doc(fixture.Stanza(1, 2))
	req := song.LyricsRequest{Lyrics: &doc}

	got := req.Validate()

	fixture.AssertIssues(t, got, []string{"stanzas[0].translations"}, nil)
}

func TestLyricsRequestValidate_MissingSchemaVersionIsError(t *testing.T) {
	req := song.LyricsRequest{Lyrics: &lyrics.Document{Stanzas: []lyrics.Stanza{}}}

	got := req.Validate()

	if got.OK() {
		t.Errorf("result = %+v, want an error for the missing schema version", got)
	}
}

func TestLyricsRequestValidate_UnusedFootnoteIsOnlyAWarning(t *testing.T) {
	req := song.LyricsRequest{Footnotes: []lyrics.Footnote{{ID: 1, Text: "catatan"}}}

	got := req.Validate()

	fixture.AssertIssues(t, got, nil, []string{"footnotes[0]"})
}

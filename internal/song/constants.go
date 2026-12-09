package song

const (
	StatusDraft     = "draft"
	StatusPublished = "published"

	// JSON STORED WHEN A SONG IS CREATED WITHOUT MEDIA LINKS
	emptyMediaLinks = `{}`

	// JSON STORED WHEN A SONG IS CREATED, LYRICS AND FOOTNOTES ARE FILLED BY THE LYRICS ENDPOINT
	emptyLyrics    = `{"schemaVersion":1,"stanzas":[]}`
	emptyFootnotes = `[]`

	// SCHEMA VERSION OF THE LYRICS DOCUMENT WRITTEN BY THIS API
	lyricsSchemaVersion = 1

	// MAX LENGTH IN CHARACTERS, NOT BYTES, BECAUSE TEXT IS OFTEN JAPANESE
	titleMaxLen       = 200
	nameMaxLen        = 200
	coverURLMaxLen    = 500
	descriptionMaxLen = 5000

	// MAX ITEMS IN ONE LIST OF THE RELATIONS ENDPOINT
	relationMaxItems = 50

	// YEAR RANGE THAT IS ACCEPTED FOR A SONG
	yearMin = 1900
	yearMax = 2100
)

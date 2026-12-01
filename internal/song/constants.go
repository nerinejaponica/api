package song

const (
	StatusDraft     = "draft"
	StatusPublished = "published"

	pgUniqueViolation = "23505"

	// JSON STORED WHEN A SONG IS CREATED WITHOUT THESE COLUMNS
	emptyMediaLinks = `{}`
	emptyLyrics     = `{"schemaVersion":1,"stanzas":[]}`
	emptyFootnotes  = `[]`
)

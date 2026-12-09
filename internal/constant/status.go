package constant

const (
	HealthOK       = "ok"
	HealthDegraded = "degraded"
	DatabaseUp     = "up"
	DatabaseDown   = "down"
)

// STATUS OF CONTENT THAT CAN BE PUBLISHED, STORED IN THE status COLUMN
const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)

// KINDS OF A SOURCE, STORED IN THE kind COLUMN
const (
	KindAnime = "anime"
	KindGame  = "game"
	KindAlbum = "album"
	KindOther = "lainnya"
)

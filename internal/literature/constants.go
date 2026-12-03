package literature

import "github.com/nerinejaponica/api/internal/constant"

const (
	StatusDraft     = constant.StatusDraft
	StatusPublished = constant.StatusPublished

	// JSON STORED WHEN FOOTNOTES ARE NOT SENT
	emptyFootnotes = `[]`

	// MAX LENGTH IN CHARACTERS, NOT BYTES, BECAUSE TEXT IS OFTEN JAPANESE
	titleMaxLen    = 200
	authorMaxLen   = 200
	urlMaxLen      = 500
	footnoteMaxLen = 2000

	// YEAR RANGE THAT IS ACCEPTED FOR A LITERATURE, WIDER THAN SONGS BECAUSE CLASSICS CAN BE OLD
	yearMin = 1000
	yearMax = 2100
)

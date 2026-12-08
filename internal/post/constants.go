package post

import "github.com/nerinejaponica/api/internal/constant"

const (
	StatusDraft     = constant.StatusDraft
	StatusPublished = constant.StatusPublished

	// MAX LENGTH IN CHARACTERS, NOT BYTES, BECAUSE TEXT IS OFTEN JAPANESE
	titleMaxLen   = 200
	excerptMaxLen = 500
	urlMaxLen     = 500
)

package validate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/nerinejaponica/api/internal/constant"
)

const (
	SlugMaxLen = 200
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func MsgMaxLen(n int) string {
	return fmt.Sprintf(constant.MsgMaxLenFmt, n)
}

func MsgYearRange(min, max int) string {
	return fmt.Sprintf(constant.MsgYearRangeFmt, min, max)
}

func SlugError(slug string) string {
	// RETURN THE FIRST RULE THAT SLUG VIOLATES
	switch {
	case slug == "":
		return constant.MsgFieldRequired
	case len(slug) > SlugMaxLen:
		return MsgMaxLen(SlugMaxLen)
	case !slugPattern.MatchString(slug):
		return constant.MsgSlugFormat
	}
	// EMPTY STRING MEANS SLUG IS VALID
	return ""
}

// TrimmedOrNil TRIMS AN OPTIONAL TEXT, NIL OR EMPTY AFTER TRIM MEANS NOT SENT
func TrimmedOrNil(s *string) *string {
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

// CheckLen ADDS AN ERROR FOR THE FIELD WHEN THE TEXT IS LONGER THAN max CHARACTERS, IT NEVER REPLACES AN EARLIER ERROR OF THE SAME FIELD
func CheckLen(errs map[string]string, field string, value *string, max int) {
	if value == nil || utf8.RuneCountInString(*value) <= max {
		return
	}
	// KEEP THE FIRST ERROR OF A FIELD
	if _, taken := errs[field]; !taken {
		errs[field] = MsgMaxLen(max)
	}
}

// Slug ADDS AN ERROR FOR THE slug FIELD WHEN THE SLUG BREAKS A RULE
func Slug(errs map[string]string, slug string) {
	if msg := SlugError(slug); msg != "" {
		errs["slug"] = msg
	}
}

// RequiredText ADDS AN ERROR WHEN THE TEXT IS EMPTY OR LONGER THAN max CHARACTERS
func RequiredText(errs map[string]string, field, value string, max int) {
	if value == "" {
		errs[field] = constant.MsgFieldRequired
	}
	CheckLen(errs, field, &value, max)
}

// Status ADDS AN ERROR FOR THE status FIELD WHEN IT IS NOT draft OR published
func Status(errs map[string]string, status string) {
	if status != constant.StatusDraft && status != constant.StatusPublished {
		errs["status"] = constant.MsgInvalidStatus
	}
}

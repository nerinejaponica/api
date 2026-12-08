package httpx

import (
	"errors"
	"net/http"
)

// ErrorRule MAPS ONE KNOWN ERROR OF A SERVICE TO THE ANSWER THE CLIENT GETS
type ErrorRule struct {
	Err     error
	Status  int
	Code    string
	Message string
	Details any
}

// WriteError ANSWERS WITH THE FIRST RULE THAT MATCHES err, ANY OTHER ERROR IS AN INTERNAL ERROR
func WriteError(w http.ResponseWriter, r *http.Request, err error, rules ...ErrorRule) {
	for _, rule := range rules {
		if errors.Is(err, rule.Err) {
			Error(w, rule.Status, rule.Code, rule.Message, rule.Details)
			return
		}
	}
	InternalError(w, r, err)
}

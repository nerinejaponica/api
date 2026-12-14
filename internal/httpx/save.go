package httpx

import (
	"context"
	"net/http"

	"github.com/nerinejaponica/api/internal/constant"
)

// Saveable IS A REQUEST BODY THAT CLEANS ITSELF AFTER DECODING, T IS THE BODY AND *T HAS THE Normalize METHOD
type Saveable[T any] interface {
	*T
	Normalize()
}

// Validated IS A Saveable BODY THAT ALSO CHECKS ITSELF, THE RESULT HAS ONE MESSAGE PER INVALID FIELD
type Validated[T any] interface {
	Saveable[T]
	Validate() map[string]string
}

// DecodeSave DECODES AND NORMALIZES THE BODY OF CREATE AND UPDATE, AND WRITES THE ERROR WHEN THE BODY IS NOT VALID JSON
func DecodeSave[T any, P Saveable[T]](w http.ResponseWriter, r *http.Request) (T, bool) {
	var req T
	if err := DecodeJSON(w, r, &req); err != nil {
		Error(w, http.StatusBadRequest, constant.CodeInvalidJSON, err.Error(), nil)
		var zero T
		return zero, false
	}
	P(&req).Normalize()
	return req, true
}

// Invalid ANSWERS 422 WITH THE ERROR OF EACH FIELD AND TELLS IF IT DID, errs IS EMPTY WHEN THE REQUEST IS VALID
func Invalid(w http.ResponseWriter, message string, errs map[string]string) bool {
	if len(errs) == 0 {
		return false
	}
	Error(w, http.StatusUnprocessableEntity, constant.CodeValidationFailed, message, errs)
	return true
}

// validateBody RUNS THE Validate OF THE BODY AND THEN THE EXTRA checks THAT NEED SETTINGS THE BODY DOES NOT HAVE, THE FIRST ERROR OF A FIELD WINS
func validateBody[T any, P Validated[T]](req T, checks []func(T) map[string]string) map[string]string {
	// RUN THE VALIDATE OF THE BODY FIRST
	errs := P(&req).Validate()
	for _, check := range checks {
		// ADD THE ERRORS OF EACH EXTRA CHECK WITHOUT OVERWRITING AN EARLIER ERROR OF THE SAME FIELD
		for field, message := range check(req) {
			if _, taken := errs[field]; !taken {
				errs[field] = message
			}
		}
	}
	return errs
}

// ServeByID PARSES THE ID OF THE PATH, FETCHES ONE ROW AND WRITES IT AS JSON
func ServeByID[T any](w http.ResponseWriter, r *http.Request, get func(context.Context, int64) (T, error), rules ...ErrorRule) {
	// PARSE ID FROM PATH
	id, ok := ParseID(w, r)
	if !ok {
		return
	}

	// FETCH THE ROW
	item, err := get(r.Context(), id)
	if err != nil {
		WriteError(w, r, err, rules...)
		return
	}
	// SUCCESS
	JSON(w, http.StatusOK, item)
}

// ServeUpdate PARSES THE ID, DECODES AND CHECKS THE BODY, UPDATES THE ROW AND WRITES IT AS JSON, rules GIVES THE KNOWN ERRORS OF THAT BODY
func ServeUpdate[T any, P Validated[T], R any](
	w http.ResponseWriter,
	r *http.Request,
	invalid string,
	update func(context.Context, int64, T) (R, error),
	rules func(T) []ErrorRule,
	checks ...func(T) map[string]string,
) {
	// PARSE ID FROM PATH
	id, ok := ParseID(w, r)
	if !ok {
		return
	}

	// DECODE AND NORMALIZE THE BODY
	req, ok := DecodeSave[T, P](w, r)
	if !ok {
		return
	}

	// VALIDATE THE BODY
	if Invalid(w, invalid, validateBody[T, P](req, checks)) {
		return
	}

	// UPDATE THE ROW
	item, err := update(r.Context(), id, req)
	if err != nil {
		WriteError(w, r, err, rules(req)...)
		return
	}
	// SUCCESS
	JSON(w, http.StatusOK, item)
}

// ServeDelete PARSES THE ID OF THE PATH AND DELETES THE ROW, NOTHING IS LEFT TO RETURN
func ServeDelete(w http.ResponseWriter, r *http.Request, del func(context.Context, int64) error, rules ...ErrorRule) {
	// PARSE ID FROM PATH
	id, ok := ParseID(w, r)
	if !ok {
		return
	}

	// DELETE THE ROW
	err := del(r.Context(), id)
	if err != nil {
		WriteError(w, r, err, rules...)
		return
	}
	// SUCCESS
	w.WriteHeader(http.StatusNoContent)
}

// ServeCreate DECODES AND CHECKS THE BODY, CREATES THE ROW AND WRITES IT AS JSON, prepare FILLS DEFAULTS BEFORE THE CHECK
func ServeCreate[T any, P Validated[T], R any](
	w http.ResponseWriter,
	r *http.Request,
	invalid string,
	prepare func(*T),
	create func(context.Context, T) (R, error),
	rules func(T) []ErrorRule,
	checks ...func(T) map[string]string,
) {
	// DECODE AND NORMALIZE THE BODY
	req, ok := DecodeSave[T, P](w, r)
	if !ok {
		return
	}

	// FILL DEFAULTS, THEN VALIDATE THE BODY
	prepare(&req)
	if Invalid(w, invalid, validateBody[T, P](req, checks)) {
		return
	}

	// CREATE THE ROW
	item, err := create(r.Context(), req)
	if err != nil {
		WriteError(w, r, err, rules(req)...)
		return
	}
	// SUCCESS
	JSON(w, http.StatusCreated, item)
}

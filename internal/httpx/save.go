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

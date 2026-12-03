package httpx

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/nerinejaponica/api/internal/constant"
)

// ParseID READS THE ID FROM THE PATH, A REAL ID IS A POSITIVE WHOLE NUMBER, AND WRITES THE ERROR WHEN IT IS NOT
func ParseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, map[string]string{"id": constant.MsgIDInvalid})
		return 0, false
	}
	return id, true
}

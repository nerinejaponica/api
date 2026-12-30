package httpx

import (
	"context"
	"net/http"

	"github.com/nerinejaponica/api/internal/constant"
)

// MapPage MAPS DATABASE ROWS INTO ITEMS, CUTS THE EXTRA ROW AND BUILDS THE NEXT CURSOR
func MapPage[R, T any](rows []R, limit int, toItem func(R) T, cursorOf func(T) Cursor) ListResponse[T] {
	items := make([]T, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return NewListResponse(items, limit, cursorOf)
}

// ServeList PARSES LIMIT AND CURSOR, FETCHES ONE PAGE AND WRITES IT AS JSON
func ServeList[T any](w http.ResponseWriter, r *http.Request, fetch func(context.Context, Page) (ListResponse[T], error)) {
	// PARSE LIMIT AND CURSOR
	page, errs := ParsePage(r)
	servePage(w, r, page, errs, fetch)
}

// ServeAdminList IS ServeList THAT ALSO ACCEPTS ?status=
func ServeAdminList[T any](w http.ResponseWriter, r *http.Request, fetch func(context.Context, Page) (ListResponse[T], error)) {
	// PARSE LIMIT, CURSOR AND STATUS
	page, errs := ParseAdminPage(r)
	servePage(w, r, page, errs, fetch)
}

// servePage REJECTS A BAD QUERY, OTHERWISE FETCHES THE PAGE AND WRITES IT
func servePage[T any](w http.ResponseWriter, r *http.Request, page Page, errs map[string]string, fetch func(context.Context, Page) (ListResponse[T], error)) {
	if len(errs) > 0 {
		Error(w, http.StatusBadRequest, constant.CodeInvalidQuery, constant.MsgQueryInvalid, errs)
		return
	}

	// FETCH THE PAGE
	items, err := fetch(r.Context(), page)
	if err != nil {
		InternalError(w, r, err)
		return
	}
	// SUCCESS
	JSON(w, http.StatusOK, items)
}

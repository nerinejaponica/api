package tag_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/nerinejaponica/api/internal/tag"
)

func chiWithID(c tag.Content) http.Handler {
	r := chi.NewRouter()
	r.Put("/{id}", c.Handler())
	return r
}

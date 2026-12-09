package httpx

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Catalog HOLDS WHAT THE ENDPOINTS OF A SMALL LIST NEED, ONE WITHOUT STATUS OR PAGES, T IS THE BODY AND D WHAT AN ENDPOINT RETURNS
type Catalog[T any, P Validated[T], D any] struct {
	// INVALID IS THE MESSAGE OF A 422, DEFAULT FILLS A NEW ROW BEFORE IT IS CHECKED AND SLUG READS THE SLUG OF THE BODY
	Invalid  string
	Default  func(*T)
	Slug     func(T) string
	NotFound ErrorRule
	InUse    ErrorRule
	Taken    ErrorRule
	List     func(context.Context) ([]D, error)
	Create   func(context.Context, T) (D, error)
	Update   func(context.Context, int64, T) (D, error)
	Delete   func(context.Context, int64) error
}

func (c Catalog[T, P, D]) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", c.serveAll)
	return r
}

// AdminRoutes MOUNTS CREATE, UPDATE AND DELETE
func (c Catalog[T, P, D]) AdminRoutes() chi.Router {
	r := chi.NewRouter()
	r.Delete("/{id}", func(w http.ResponseWriter, req *http.Request) {
		ServeDelete(w, req, c.Delete, c.InUse, c.NotFound)
	})
	r.Put("/{id}", func(w http.ResponseWriter, req *http.Request) {
		ServeUpdate[T, P](w, req, c.Invalid, c.Update, c.updateRules)
	})
	r.Post("/", func(w http.ResponseWriter, req *http.Request) {
		ServeCreate[T, P](w, req, c.Invalid, c.prepare, c.Create, c.createRules)
	})
	return r
}

// serveAll WRITES EVERY ROW IN THE SAME SHAPE AS A LIST, WITH NO NEXT PAGE
func (c Catalog[T, P, D]) serveAll(w http.ResponseWriter, r *http.Request) {
	// FETCH EVERY ROW
	rows, err := c.List(r.Context())
	if err != nil {
		InternalError(w, r, err)
		return
	}
	// NEVER RETURN NULL LIST
	if rows == nil {
		rows = []D{}
	}
	// SUCCESS
	JSON(w, http.StatusOK, ListResponse[D]{Data: rows})
}

func (c Catalog[T, P, D]) prepare(body *T) {
	if c.Default == nil {
		return
	}
	c.Default(body)
}

func (c Catalog[T, P, D]) createRules(body T) []ErrorRule {
	return []ErrorRule{withSlug(c.Taken, c.Slug(body))}
}

func (c Catalog[T, P, D]) updateRules(body T) []ErrorRule {
	return []ErrorRule{c.NotFound, withSlug(c.Taken, c.Slug(body))}
}

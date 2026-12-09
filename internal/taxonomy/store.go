// Package taxonomy HOLDS THE PARTS THAT ARTISTS, SOURCES AND TAGS SHARE, THEY ARE SMALL LISTS WITHOUT STATUS THAT SONGS AND LITERATURE POINT TO
package taxonomy

import (
	"context"
	"errors"
	"fmt"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/dbx"
	"github.com/nerinejaponica/api/internal/httpx"
)

// MAX LENGTH IN CHARACTERS OF A NAME, NOT BYTES, BECAUSE NAMES ARE OFTEN JAPANESE
const NameMaxLen = 200

var (
	ErrNotFound  = errors.New(constant.MsgTaxonomyNotFound)
	ErrSlugTaken = errors.New(constant.MsgSlugTaken)
	ErrInUse     = errors.New(constant.MsgTaxonomyInUse)
)

// Store LINKS THE DATABASE CALLS OF ONE KIND OF ROW TO ITS ENDPOINTS, Row IS THE DATABASE MODEL, T THE BODY AND D THE RESPONSE
type Store[Row, T any, P httpx.Validated[T], D any] struct {
	// Name IS USED IN ERROR MESSAGES, Slug READS THE SLUG OF THE BODY AND Default FILLS A NEW ROW BEFORE IT IS CHECKED
	Name    string
	Labels  constant.Labels
	Slug    func(T) string
	Default func(*T)
	// DATABASE CALLS AND THE MAPPING OF A ROW INTO A RESPONSE
	List   func(context.Context) ([]Row, error)
	Create func(context.Context, T) (Row, error)
	Update func(context.Context, int64, T) (Row, error)
	Delete func(context.Context, int64) (int64, error)
	Map    func(Row) D
}

// Catalog BUILDS THE ENDPOINTS OF THE STORE
func (s Store[Row, T, P, D]) Catalog() httpx.Catalog[T, P, D] {
	return httpx.Catalog[T, P, D]{
		Invalid:  s.Labels.Invalid,
		Default:  s.Default,
		Slug:     s.Slug,
		NotFound: httpx.NotFound(ErrNotFound, s.Labels.NotFound),
		InUse:    httpx.Conflict(ErrInUse, constant.CodeTaxonomyInUse, s.Labels.InUse),
		Taken:    httpx.Conflict(ErrSlugTaken, constant.CodeSlugTaken, s.Labels.Taken),
		List:     s.all,
		Create:   s.add,
		Update:   s.change,
		Delete:   s.remove,
	}
}

// all RETURNS EVERY ROW
func (s Store[Row, T, P, D]) all(ctx context.Context) ([]D, error) {
	// GET EVERY ROW FROM DATABASE
	rows, err := s.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", s.Name, err)
	}
	// MAP ROWS INTO RESPONSES
	items := make([]D, 0, len(rows))
	for _, row := range rows {
		items = append(items, s.Map(row))
	}
	return items, nil
}

// add INSERTS A ROW, A SLUG THAT IS TAKEN IS A KNOWN ERROR
func (s Store[Row, T, P, D]) add(ctx context.Context, req T) (D, error) {
	row, err := s.Create(ctx, req)
	err = dbx.Saved("create "+s.Name, err, nil, ErrSlugTaken)
	if err != nil {
		var zero D
		return zero, err
	}
	return s.Map(row), nil
}

// change REPLACES EVERY COLUMN OF A ROW, OPTIONAL COLUMNS NOT SENT BECOME NULL
func (s Store[Row, T, P, D]) change(ctx context.Context, id int64, req T) (D, error) {
	row, err := s.Update(ctx, id, req)
	err = dbx.Saved("update "+s.Name, err, ErrNotFound, ErrSlugTaken)
	if err != nil {
		var zero D
		return zero, err
	}
	return s.Map(row), nil
}

// remove DELETES A ROW THAT NO SONG OR LITERATURE POINTS TO, THE DATABASE REFUSES THE OTHERS
func (s Store[Row, T, P, D]) remove(ctx context.Context, id int64) error {
	deleted, err := s.Delete(ctx, id)
	return dbx.Removed("delete "+s.Name, deleted, err, ErrNotFound, ErrInUse)
}

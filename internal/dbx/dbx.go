// Package dbx HOLDS SMALL HELPERS BETWEEN GO VALUES AND DATABASE VALUES, SHARED BY EVERY DOMAIN PACKAGE
package dbx

import (
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
)

// Text TURNS AN OPTIONAL STRING INTO A NULLABLE COLUMN VALUE, NIL BECOMES SQL NULL
func Text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// Int2 TURNS AN OPTIONAL NUMBER INTO A NULLABLE COLUMN VALUE, NIL BECOMES SQL NULL
func Int2(n *int16) pgtype.Int2 {
	if n == nil {
		return pgtype.Int2{}
	}
	return pgtype.Int2{Int16: *n, Valid: true}
}

// TextPtr TURNS A NULLABLE COLUMN INTO AN OPTIONAL STRING, NULL BECOMES JSON null
func TextPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

// Int2Ptr TURNS A NULLABLE COLUMN INTO AN OPTIONAL NUMBER, NULL BECOMES JSON null
func Int2Ptr(n pgtype.Int2) *int16 {
	if !n.Valid {
		return nil
	}
	return &n.Int16
}

// IsUniqueViolation TELLS IF THE DATABASE REFUSED A ROW BECAUSE A UNIQUE VALUE IS ALREADY TAKEN
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == constant.PgUniqueViolation
}

// IsForeignKeyViolation TELLS IF THE DATABASE REFUSED A DELETE BECAUSE OTHER ROWS STILL POINT TO THE ROW, RESTRICT AND OTHER ACTIONS USE DIFFERENT CODES
func IsForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == constant.PgForeignKeyViolation || pgErr.Code == constant.PgRestrictViolation
}

// Found TURNS THE ERROR OF A SINGLE ROW QUERY INTO notFound WHEN NO ROW MATCHED, op NAMES THE QUERY IN OTHER ERRORS
func Found(op string, err error, notFound error) error {
	if notFound != nil && errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// Saved IS Found FOR A QUERY THAT WRITES A ROW, A TAKEN UNIQUE VALUE BECOMES taken
func Saved(op string, err error, notFound, taken error) error {
	if IsUniqueViolation(err) {
		return taken
	}
	return Found(op, err, notFound)
}

// Removed IS Found FOR A DELETE THAT COUNTS ROWS, NO ROW DELETED BECOMES notFound AND A ROW STILL IN USE BECOMES inUse
func Removed(op string, deleted int64, err error, notFound, inUse error) error {
	if IsForeignKeyViolation(err) {
		return inUse
	}
	err = Found(op, err, nil)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return notFound
	}
	return nil
}

// Keyset TURNS A PAGE INTO THE PARAMETERS EVERY KEYSET LIST QUERY TAKES, ONE EXTRA ROW IS ASKED TO KNOW IF ANOTHER PAGE EXISTS
func Keyset(page httpx.Page) (size int32, publishedAt *time.Time, id pgtype.Int8) {
	size = int32(page.Limit + 1)
	if page.Cursor != nil {
		publishedAt = page.Cursor.PublishedAt
		id = pgtype.Int8{Int64: page.Cursor.ID, Valid: true}
	}
	return size, publishedAt, id
}

// MapAll MAPS EVERY ROW INTO ITS RESPONSE, THE RESULT IS NEVER nil SO IT BECOMES [] AND NOT null IN JSON
func MapAll[Row, R any](rows []Row, toItem func(Row) R) []R {
	items := make([]R, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return items
}

// Package dbx HOLDS SMALL HELPERS BETWEEN GO VALUES AND DATABASE VALUES, SHARED BY EVERY DOMAIN PACKAGE
package dbx

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const pgUniqueViolation = "23505"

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
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation
}

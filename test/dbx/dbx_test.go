package dbx_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nerinejaponica/api/internal/dbx"
)

func TestText_NilBecomesNull(t *testing.T) {
	got := dbx.Text(nil)

	if got.Valid {
		t.Errorf("got %+v, want NULL", got)
	}
}

func TestText_ValueIsKept(t *testing.T) {
	s := "太宰治"

	got := dbx.Text(&s)

	if !got.Valid || got.String != "太宰治" {
		t.Errorf("got %+v, want a valid 太宰治", got)
	}
}

func TestInt2_NilBecomesNull(t *testing.T) {
	got := dbx.Int2(nil)

	if got.Valid {
		t.Errorf("got %+v, want NULL", got)
	}
}

func TestInt2_ValueIsKept(t *testing.T) {
	n := int16(1948)

	got := dbx.Int2(&n)

	if !got.Valid || got.Int16 != 1948 {
		t.Errorf("got %+v, want a valid 1948", got)
	}
}

func TestTextPtr_NullBecomesNil(t *testing.T) {
	if got := dbx.TextPtr(pgtype.Text{}); got != nil {
		t.Errorf("got %v, want nil", *got)
	}
}

func TestTextPtr_ValueIsKept(t *testing.T) {
	got := dbx.TextPtr(pgtype.Text{String: "Izayoi", Valid: true})

	if got == nil || *got != "Izayoi" {
		t.Errorf("got %v, want Izayoi", got)
	}
}

func TestInt2Ptr_NullBecomesNil(t *testing.T) {
	if got := dbx.Int2Ptr(pgtype.Int2{}); got != nil {
		t.Errorf("got %v, want nil", *got)
	}
}

func TestInt2Ptr_ValueIsKept(t *testing.T) {
	got := dbx.Int2Ptr(pgtype.Int2{Int16: 2020, Valid: true})

	if got == nil || *got != 2020 {
		t.Errorf("got %v, want 2020", got)
	}
}

func TestIsUniqueViolation_TrueForCode23505(t *testing.T) {
	if !dbx.IsUniqueViolation(&pgconn.PgError{Code: "23505"}) {
		t.Error("want true for a unique violation")
	}
}

func TestIsUniqueViolation_TrueWhenWrapped(t *testing.T) {
	err := fmt.Errorf("create: %w", &pgconn.PgError{Code: "23505"})

	if !dbx.IsUniqueViolation(err) {
		t.Error("want true for a wrapped unique violation")
	}
}

func TestIsUniqueViolation_FalseForOtherCode(t *testing.T) {
	if dbx.IsUniqueViolation(&pgconn.PgError{Code: "23503"}) {
		t.Error("want false for a foreign key violation")
	}
}

func TestIsUniqueViolation_FalseForPlainErrorAndNil(t *testing.T) {
	if dbx.IsUniqueViolation(errors.New("connection lost")) || dbx.IsUniqueViolation(nil) {
		t.Error("want false for a plain error and for nil")
	}
}

func TestMapAll_MapsEveryRowInOrder(t *testing.T) {
	got := dbx.MapAll([]int{1, 2, 3}, func(n int) string { return strings.Repeat("x", n) })

	if len(got) != 3 || got[0] != "x" || got[1] != "xx" || got[2] != "xxx" {
		t.Errorf("got %v, want x, xx, xxx", got)
	}
}

func TestMapAll_NoRowsIsEmptyNotNil(t *testing.T) {
	got := dbx.MapAll([]int(nil), func(n int) int { return n })

	if got == nil || len(got) != 0 {
		t.Errorf("got %#v, want an empty non-nil slice", got)
	}
}

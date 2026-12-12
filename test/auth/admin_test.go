package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/test/mock"
)

func TestNormalizeEmail_TrimsAndLowercases(t *testing.T) {
	got, err := auth.NormalizeEmail("  Admin@Example.COM ")

	if err != nil || got != "admin@example.com" {
		t.Errorf("got = %q, err = %v, want admin@example.com", got, err)
	}
}

func TestNormalizeEmail_InvalidIsRefused(t *testing.T) {
	for _, email := range []string{"", "admin", "admin@", "Admin <admin@example.com>"} {
		if _, err := auth.NormalizeEmail(email); !errors.Is(err, auth.ErrEmailInvalid) {
			t.Errorf("email %q: err = %v, want ErrEmailInvalid", email, err)
		}
	}
}

func TestCreateAdmin_SavesNormalizedEmailAndHash(t *testing.T) {
	querier := mock.NewMockQuerier(gomock.NewController(t))
	querier.EXPECT().CreateAdmin(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, arg db.CreateAdminParams) (db.AdminUser, error) {
			if arg.Email != "admin@example.com" || !auth.CheckPassword(arg.PasswordHash, "correct horse battery") {
				t.Errorf("params = %+v, want lowercase email and a matching hash", arg)
			}
			return db.AdminUser{ID: 1, Email: arg.Email, PasswordHash: arg.PasswordHash}, nil
		})

	admin, err := auth.CreateAdmin(context.Background(), querier, " Admin@Example.com ", "correct horse battery")

	if err != nil || admin.ID != 1 {
		t.Errorf("admin = %+v, err = %v, want id 1", admin, err)
	}
}

func TestCreateAdmin_InvalidInputNeverReachesDatabase(t *testing.T) {
	querier := mock.NewMockQuerier(gomock.NewController(t))

	_, emailErr := auth.CreateAdmin(context.Background(), querier, "nope", "correct horse battery")
	_, passwordErr := auth.CreateAdmin(context.Background(), querier, "admin@example.com", "short")

	if !errors.Is(emailErr, auth.ErrEmailInvalid) || !errors.Is(passwordErr, auth.ErrPasswordTooShort) {
		t.Errorf("errors = %v, %v, want ErrEmailInvalid and ErrPasswordTooShort", emailErr, passwordErr)
	}
}

func TestCreateAdmin_TakenEmailIsMapped(t *testing.T) {
	querier := mock.NewMockQuerier(gomock.NewController(t))
	querier.EXPECT().CreateAdmin(gomock.Any(), gomock.Any()).Return(db.AdminUser{}, &pgconn.PgError{Code: "23505"})

	_, err := auth.CreateAdmin(context.Background(), querier, "admin@example.com", "correct horse battery")

	if !errors.Is(err, auth.ErrEmailTaken) {
		t.Errorf("err = %v, want ErrEmailTaken", err)
	}
}

func TestCreateAdmin_OtherDatabaseErrorIsWrapped(t *testing.T) {
	boom := errors.New("boom")
	querier := mock.NewMockQuerier(gomock.NewController(t))
	querier.EXPECT().CreateAdmin(gomock.Any(), gomock.Any()).Return(db.AdminUser{}, boom)

	_, err := auth.CreateAdmin(context.Background(), querier, "admin@example.com", "correct horse battery")

	if !errors.Is(err, boom) || errors.Is(err, auth.ErrEmailTaken) {
		t.Errorf("err = %v, want the wrapped database error", err)
	}
}

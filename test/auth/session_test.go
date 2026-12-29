package auth_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/test/mock"
)

func readSession(t *testing.T, changedAt *time.Time, storeErr error) error {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	querier.EXPECT().GetAdminPasswordChangedAt(gomock.Any(), int64(7)).Return(changedAt, storeErr)
	issuer := newIssuer(testSecret, fixedNow)
	token, _, _ := issuer.Issue(7, "admin@example.com")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
	_, err := auth.NewSessions(issuer, querier).FromRequest(req)
	return err
}

func TestSessions_PasswordNeverChangedIsAlive(t *testing.T) {
	if err := readSession(t, nil, nil); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestSessions_TokenOfTheSameSecondIsAlive(t *testing.T) {
	changedAt := fixedNow.Add(500 * time.Millisecond)

	if err := readSession(t, &changedAt, nil); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestSessions_TokenBeforePasswordChangeIsRefused(t *testing.T) {
	changedAt := fixedNow.Add(time.Second)

	if err := readSession(t, &changedAt, nil); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

func TestSessions_DeletedAdminIsRefused(t *testing.T) {
	if err := readSession(t, nil, pgx.ErrNoRows); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

func TestSessions_DatabaseErrorIsNotALogout(t *testing.T) {
	err := readSession(t, nil, errors.New("db down"))

	if err == nil || errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("err = %v, want the database error", err)
	}
}

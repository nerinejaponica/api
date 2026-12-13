package auth_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/test/mock"
)

const loginPassword = "correct horse battery"

var loginAdmin = sync.OnceValue(func() db.AdminUser {
	hash, _ := auth.HashPassword(loginPassword)
	return db.AdminUser{ID: 7, Email: "admin@example.com", PasswordHash: hash}
})

func newLoginService(t *testing.T) (auth.LoginService, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return auth.NewLoginService(querier, func() time.Time { return fixedNow }), querier
}

func expectCount(querier *mock.MockQuerier, count int64) {
	querier.EXPECT().CountLoginAttempts(gomock.Any(), db.CountLoginAttemptsParams{
		Email: "admin@example.com",
		Since: fixedNow.Add(-auth.LoginWindow),
	}).Return(count, nil)
}

func TestLogin_SuccessClearsAttempts(t *testing.T) {
	service, querier := newLoginService(t)
	expectCount(querier, auth.MaxLoginFailures-1)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), "admin@example.com").Return(loginAdmin(), nil)
	querier.EXPECT().DeleteLoginAttempts(gomock.Any(), "admin@example.com").Return(nil)
	querier.EXPECT().DeleteOldLoginAttempts(gomock.Any(), fixedNow.Add(-auth.LoginWindow)).Return(nil)

	admin, err := service.Login(context.Background(), " Admin@Example.com ", loginPassword)

	if err != nil || admin.ID != 7 {
		t.Errorf("admin = %+v, err = %v, want id 7", admin, err)
	}
}

func TestLogin_WrongPasswordCountsAsFailure(t *testing.T) {
	service, querier := newLoginService(t)
	expectCount(querier, 0)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), "admin@example.com").Return(loginAdmin(), nil)
	querier.EXPECT().CreateLoginAttempt(gomock.Any(), "admin@example.com").Return(nil)

	_, err := service.Login(context.Background(), "admin@example.com", "wrong password here")

	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("err = %v, want ErrInvalidCredentials", err)
	}
}

func TestLogin_UnknownEmailCountsAsFailureAndLooksLikeWrongPassword(t *testing.T) {
	service, querier := newLoginService(t)
	expectCount(querier, 0)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), "admin@example.com").Return(db.AdminUser{}, pgx.ErrNoRows)
	querier.EXPECT().CreateLoginAttempt(gomock.Any(), "admin@example.com").Return(nil)

	_, err := service.Login(context.Background(), "admin@example.com", loginPassword)

	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("err = %v, want ErrInvalidCredentials", err)
	}
}

func TestLogin_MalformedEmailNeverReachesDatabase(t *testing.T) {
	service, _ := newLoginService(t)

	_, err := service.Login(context.Background(), "not-an-email", loginPassword)

	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("err = %v, want ErrInvalidCredentials", err)
	}
}

func TestLogin_TooManyFailuresSkipsPasswordCheck(t *testing.T) {
	service, querier := newLoginService(t)
	expectCount(querier, auth.MaxLoginFailures)

	_, err := service.Login(context.Background(), "admin@example.com", loginPassword)

	if !errors.Is(err, auth.ErrTooManyAttempts) {
		t.Errorf("err = %v, want ErrTooManyAttempts", err)
	}
}

func TestLogin_CountErrorIsReturned(t *testing.T) {
	service, querier := newLoginService(t)
	querier.EXPECT().CountLoginAttempts(gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db down"))

	_, err := service.Login(context.Background(), "admin@example.com", loginPassword)

	if err == nil || errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestLogin_LookupErrorIsReturned(t *testing.T) {
	service, querier := newLoginService(t)
	expectCount(querier, 0)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(db.AdminUser{}, errors.New("db down"))

	_, err := service.Login(context.Background(), "admin@example.com", loginPassword)

	if err == nil || errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestLogin_CreateAttemptErrorIsReturned(t *testing.T) {
	service, querier := newLoginService(t)
	expectCount(querier, 0)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(loginAdmin(), nil)
	querier.EXPECT().CreateLoginAttempt(gomock.Any(), gomock.Any()).Return(errors.New("db down"))

	_, err := service.Login(context.Background(), "admin@example.com", "wrong password here")

	if err == nil || errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestLogin_DeleteAttemptsErrorIsReturned(t *testing.T) {
	service, querier := newLoginService(t)
	expectCount(querier, 0)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(loginAdmin(), nil)
	querier.EXPECT().DeleteLoginAttempts(gomock.Any(), gomock.Any()).Return(errors.New("db down"))

	_, err := service.Login(context.Background(), "admin@example.com", loginPassword)

	if err == nil {
		t.Error("err = nil, want the database error")
	}
}

func TestLogin_DeleteOldAttemptsErrorIsReturned(t *testing.T) {
	service, querier := newLoginService(t)
	expectCount(querier, 0)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(loginAdmin(), nil)
	querier.EXPECT().DeleteLoginAttempts(gomock.Any(), gomock.Any()).Return(nil)
	querier.EXPECT().DeleteOldLoginAttempts(gomock.Any(), gomock.Any()).Return(errors.New("db down"))

	_, err := service.Login(context.Background(), "admin@example.com", loginPassword)

	if err == nil {
		t.Error("err = nil, want the database error")
	}
}

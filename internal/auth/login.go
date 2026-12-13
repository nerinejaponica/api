package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
)

var (
	ErrInvalidCredentials = errors.New(constant.MsgLoginInvalid)
	ErrTooManyAttempts    = errors.New(constant.MsgLoginTooMany)
)

// LoginStore IS THE PART OF THE DATABASE THAT LOGIN USES
type LoginStore interface {
	GetAdminByEmail(ctx context.Context, email string) (db.AdminUser, error)
	CountLoginAttempts(ctx context.Context, arg db.CountLoginAttemptsParams) (int64, error)
	CreateLoginAttempt(ctx context.Context, email string) error
	DeleteLoginAttempts(ctx context.Context, email string) error
	DeleteOldLoginAttempts(ctx context.Context, before time.Time) error
}

// dummyHash IS CHECKED WHEN THE EMAIL DOES NOT EXIST, SO AN UNKNOWN EMAIL TAKES AS LONG AS A WRONG PASSWORD
var dummyHash = sync.OnceValue(func() string {
	hash, _ := bcrypt.GenerateFromPassword([]byte("dummy-password"), bcryptCost)
	return string(hash)
})

// LoginService CHECKS EMAIL AND PASSWORD AND LIMITS FAILED TRIES PER EMAIL
type LoginService struct {
	store LoginStore
	now   func() time.Time
}

func NewLoginService(store LoginStore, now func() time.Time) LoginService {
	return LoginService{store: store, now: now}
}

// Login RETURNS THE ADMIN WHEN EMAIL AND PASSWORD MATCH. IT NEVER TELLS WHETHER THE EMAIL EXISTS
func (s LoginService) Login(ctx context.Context, email, password string) (db.AdminUser, error) {
	// A MALFORMED EMAIL IS A WRONG LOGIN, NOT A SPECIAL ERROR
	email, err := NormalizeEmail(email)
	if err != nil {
		return db.AdminUser{}, ErrInvalidCredentials
	}

	// REFUSE WHEN THE EMAIL FAILED TOO OFTEN, BEFORE ANY PASSWORD CHECK
	failures, err := s.store.CountLoginAttempts(ctx, db.CountLoginAttemptsParams{Email: email, Since: s.now().Add(-LoginWindow)})
	if err != nil {
		return db.AdminUser{}, fmt.Errorf("count login attempts: %w", err)
	}
	if failures >= MaxLoginFailures {
		return db.AdminUser{}, ErrTooManyAttempts
	}

	// FIND THE ADMIN, AN UNKNOWN EMAIL STILL PAYS THE HASH COST AND COUNTS AS A FAILURE
	admin, err := s.store.GetAdminByEmail(ctx, email)
	known := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return db.AdminUser{}, fmt.Errorf("get admin: %w", err)
	}
	hash := dummyHash()
	if known {
		hash = admin.PasswordHash
	}
	if !CheckPassword(hash, password) || !known {
		if err := s.store.CreateLoginAttempt(ctx, email); err != nil {
			return db.AdminUser{}, fmt.Errorf("create login attempt: %w", err)
		}
		return db.AdminUser{}, ErrInvalidCredentials
	}

	// FORGET THE FAILED TRIES OF THIS EMAIL AND CLEAN OLD ONES OF EVERYBODY
	if err := s.store.DeleteLoginAttempts(ctx, email); err != nil {
		return db.AdminUser{}, fmt.Errorf("delete login attempts: %w", err)
	}
	if err := s.store.DeleteOldLoginAttempts(ctx, s.now().Add(-LoginWindow)); err != nil {
		return db.AdminUser{}, fmt.Errorf("delete old login attempts: %w", err)
	}
	return admin, nil
}

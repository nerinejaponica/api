package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/dbx"
)

var (
	ErrEmailInvalid = errors.New(constant.MsgAdminEmailInvalid)
	ErrEmailTaken   = errors.New(constant.MsgAdminEmailTaken)
)

type AdminCreator interface {
	CreateAdmin(ctx context.Context, arg db.CreateAdminParams) (db.AdminUser, error)
}

// NormalizeEmail TRIMS AND LOWERCASES THE EMAIL AND REFUSES ANYTHING THAT IS NOT A PLAIN ADDRESS
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	// REFUSE VALUE THAT IS NOT AN ADDRESS OR HAS A DISPLAY NAME AROUND IT
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", ErrEmailInvalid
	}
	return email, nil
}

// CreateAdmin SAVES A NEW ADMIN WITH A HASHED PASSWORD
func CreateAdmin(ctx context.Context, q AdminCreator, email, password string) (db.AdminUser, error) {
	// VALIDATE INPUT BEFORE TOUCHING THE DATABASE
	email, err := NormalizeEmail(email)
	if err != nil {
		return db.AdminUser{}, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return db.AdminUser{}, err
	}

	// SAVE THE ADMIN, A TAKEN EMAIL IS A UNIQUE VIOLATION
	admin, err := q.CreateAdmin(ctx, db.CreateAdminParams{Email: email, PasswordHash: hash})
	if dbx.IsUniqueViolation(err) {
		return db.AdminUser{}, ErrEmailTaken
	}
	if err != nil {
		return db.AdminUser{}, fmt.Errorf("create admin: %w", err)
	}
	return admin, nil
}

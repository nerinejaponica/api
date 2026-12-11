package auth

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/nerinejaponica/api/internal/constant"
)

var (
	ErrPasswordTooShort = errors.New(constant.MsgAdminPasswordTooShort)
	ErrPasswordTooLong  = errors.New(constant.MsgAdminPasswordTooLong)
)

// HashPassword CHECKS THE PASSWORD LENGTH AND RETURNS ITS bcrypt HASH
func HashPassword(password string) (string, error) {
	// REFUSE PASSWORD THAT IS TOO SHORT OR TOO LONG FOR bcrypt
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return "", ErrPasswordTooShort
	}
	if len(password) > MaxPasswordBytes {
		return "", ErrPasswordTooLong
	}

	// HASH THE PASSWORD
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// CheckPassword TELLS IF THE PASSWORD MATCHES THE STORED HASH
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

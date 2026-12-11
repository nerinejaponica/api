package auth_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/auth"
)

func TestHashPassword_HashCanBeChecked(t *testing.T) {
	hash, err := auth.HashPassword("correct horse battery")

	if err != nil || hash == "correct horse battery" {
		t.Fatalf("hash = %q, err = %v, want a hash", hash, err)
	}
	if !auth.CheckPassword(hash, "correct horse battery") {
		t.Error("CheckPassword = false for the right password, want true")
	}
}

func TestHashPassword_SamePasswordGetsDifferentHashes(t *testing.T) {
	first, _ := auth.HashPassword("correct horse battery")
	second, _ := auth.HashPassword("correct horse battery")

	if first == second {
		t.Error("two hashes are equal, want a random salt each time")
	}
}

func TestHashPassword_TooShortIsRefused(t *testing.T) {
	_, err := auth.HashPassword(strings.Repeat("a", auth.MinPasswordLength-1))

	if !errors.Is(err, auth.ErrPasswordTooShort) {
		t.Errorf("err = %v, want ErrPasswordTooShort", err)
	}
}

func TestHashPassword_CountsCharactersNotBytes(t *testing.T) {
	_, err := auth.HashPassword(strings.Repeat("é", auth.MinPasswordLength))

	if err != nil {
		t.Errorf("err = %v, want 12 two-byte characters accepted", err)
	}
}

func TestHashPassword_TooLongIsRefused(t *testing.T) {
	_, err := auth.HashPassword(strings.Repeat("a", auth.MaxPasswordBytes+1))

	if !errors.Is(err, auth.ErrPasswordTooLong) {
		t.Errorf("err = %v, want ErrPasswordTooLong", err)
	}
}

func TestHashPassword_MaxLengthIsAccepted(t *testing.T) {
	_, err := auth.HashPassword(strings.Repeat("a", auth.MaxPasswordBytes))

	if err != nil {
		t.Errorf("err = %v, want 72 bytes accepted", err)
	}
}

func TestCheckPassword_WrongPasswordOrBadHashIsFalse(t *testing.T) {
	hash, _ := auth.HashPassword("correct horse battery")

	if auth.CheckPassword(hash, "wrong horse battery") {
		t.Error("CheckPassword = true for a wrong password, want false")
	}
	if auth.CheckPassword("not-a-hash", "correct horse battery") {
		t.Error("CheckPassword = true for a malformed hash, want false")
	}
}

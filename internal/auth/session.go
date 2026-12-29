package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// SessionStore TELLS WHEN THE PASSWORD OF AN ADMIN CHANGED LAST
type SessionStore interface {
	GetAdminPasswordChangedAt(ctx context.Context, id int64) (*time.Time, error)
}

// Sessions IS AN Issuer THAT ALSO REFUSES TOKENS SIGNED BEFORE THE LAST PASSWORD CHANGE
type Sessions struct {
	Issuer
	store SessionStore
}

func NewSessions(issuer Issuer, store SessionStore) Sessions {
	return Sessions{Issuer: issuer, store: store}
}

// FromRequest RETURNS THE CLAIMS OF THE COOKIE WHEN THE SESSION IS STILL ALIVE
func (s Sessions) FromRequest(r *http.Request) (Claims, error) {
	// CHECK THE TOKEN ITSELF FIRST, A BAD TOKEN NEVER REACHES THE DATABASE
	claims, err := s.Issuer.FromRequest(r)
	if err != nil {
		return Claims{}, err
	}

	// A DELETED ADMIN HAS NO SESSION
	changedAt, err := s.store.GetAdminPasswordChangedAt(r.Context(), claims.AdminID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Claims{}, ErrTokenInvalid
	}
	if err != nil {
		return Claims{}, fmt.Errorf("get password changed at: %w", err)
	}

	// THE TOKEN TIME HAS WHOLE SECONDS ONLY, SO THE CHANGE TIME IS CUT THE SAME WAY
	if changedAt != nil && claims.IssuedAt.Before(changedAt.Truncate(time.Second)) {
		return Claims{}, ErrTokenInvalid
	}
	return claims, nil
}

package auth

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrTokenInvalid = errors.New("token invalid")

// Claims IS WHAT A LOGIN TOKEN SAYS ABOUT THE ADMIN
type Claims struct {
	AdminID int64
	Email   string
	// ZERO WHEN THE TOKEN HAS NO ISSUE TIME
	IssuedAt time.Time
}

type tokenClaims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

// Issuer SIGNS AND READS LOGIN TOKENS
type Issuer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewIssuer(secret string, ttl time.Duration, now func() time.Time) Issuer {
	return Issuer{secret: []byte(secret), ttl: ttl, now: now}
}

// Issue SIGNS A TOKEN FOR THE ADMIN AND TELLS WHEN IT EXPIRES
func (i Issuer) Issue(adminID int64, email string) (string, time.Time, error) {
	now := i.now()
	expires := now.Add(i.ttl)
	claims := tokenClaims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(adminID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expires, nil
}

// Parse CHECKS THE SIGNATURE, THE METHOD AND THE EXPIRY OF A TOKEN AND RETURNS ITS CLAIMS
func (i Issuer) Parse(token string) (Claims, error) {
	var parsed tokenClaims
	_, err := jwt.ParseWithClaims(
		token,
		&parsed,
		func(*jwt.Token) (any, error) { return i.secret, nil },
		jwt.WithValidMethods([]string{signingMethod}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(i.now),
	)
	if err != nil {
		return Claims{}, ErrTokenInvalid
	}
	id, err := strconv.ParseInt(parsed.Subject, 10, 64)
	if err != nil || id < 1 {
		return Claims{}, ErrTokenInvalid
	}
	claims := Claims{AdminID: id, Email: parsed.Email}
	if parsed.IssuedAt != nil {
		claims.IssuedAt = parsed.IssuedAt.Time
	}
	return claims, nil
}

// FromRequest READS THE LOGIN TOKEN FROM THE COOKIE OF THE REQUEST AND RETURNS ITS CLAIMS
func (i Issuer) FromRequest(r *http.Request) (Claims, error) {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return Claims{}, ErrTokenInvalid
	}
	return i.Parse(cookie.Value)
}

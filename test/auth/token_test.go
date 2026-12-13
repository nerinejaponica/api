package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/nerinejaponica/api/internal/auth"
)

var testSecret = strings.Repeat("k", 32)

var fixedNow = time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

func newIssuer(secret string, now time.Time) auth.Issuer {
	return auth.NewIssuer(secret, 24*time.Hour, func() time.Time { return now })
}

func TestIssuer_RoundTripKeepsClaims(t *testing.T) {
	issuer := newIssuer(testSecret, fixedNow)

	token, expires, err := issuer.Issue(7, "admin@example.com")
	claims, parseErr := issuer.Parse(token)

	if err != nil || parseErr != nil || claims.AdminID != 7 || claims.Email != "admin@example.com" || !expires.Equal(fixedNow.Add(24*time.Hour)) {
		t.Errorf("claims = %+v, expires = %v, err = %v/%v, want id 7, admin@example.com, +24h", claims, expires, err, parseErr)
	}
}

func TestIssuer_ParseRefusesOtherSecret(t *testing.T) {
	token, _, _ := newIssuer(testSecret, fixedNow).Issue(7, "admin@example.com")

	_, err := newIssuer(strings.Repeat("x", 32), fixedNow).Parse(token)

	if err != auth.ErrTokenInvalid {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

func TestIssuer_ParseRefusesExpiredToken(t *testing.T) {
	token, _, _ := newIssuer(testSecret, fixedNow).Issue(7, "admin@example.com")

	_, err := newIssuer(testSecret, fixedNow.Add(24*time.Hour+time.Second)).Parse(token)

	if err != auth.ErrTokenInvalid {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

func TestIssuer_ParseRefusesTamperedToken(t *testing.T) {
	token, _, _ := newIssuer(testSecret, fixedNow).Issue(7, "admin@example.com")

	_, err := newIssuer(testSecret, fixedNow).Parse(token[:len(token)-2] + "xx")

	if err != auth.ErrTokenInvalid {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

func TestIssuer_ParseRefusesAlgNone(t *testing.T) {
	claims := jwt.RegisteredClaims{Subject: "7", ExpiresAt: jwt.NewNumericDate(fixedNow.Add(time.Hour))}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)

	_, err := newIssuer(testSecret, fixedNow).Parse(token)

	if err != auth.ErrTokenInvalid {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

func TestIssuer_ParseRefusesOtherHMACMethod(t *testing.T) {
	claims := jwt.RegisteredClaims{Subject: "7", ExpiresAt: jwt.NewNumericDate(fixedNow.Add(time.Hour))}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString([]byte(testSecret))

	_, err := newIssuer(testSecret, fixedNow).Parse(token)

	if err != auth.ErrTokenInvalid {
		t.Errorf("err = %v, want ErrTokenInvalid for HS512", err)
	}
}

func TestIssuer_ParseRefusesTokenWithoutExpiry(t *testing.T) {
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "7"}).SignedString([]byte(testSecret))

	_, err := newIssuer(testSecret, fixedNow).Parse(token)

	if err != auth.ErrTokenInvalid {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

func TestIssuer_ParseRefusesBadSubject(t *testing.T) {
	claims := jwt.RegisteredClaims{Subject: "abc", ExpiresAt: jwt.NewNumericDate(fixedNow.Add(time.Hour))}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))

	_, err := newIssuer(testSecret, fixedNow).Parse(token)

	if err != auth.ErrTokenInvalid {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

func TestIssuer_FromRequestReadsCookie(t *testing.T) {
	issuer := newIssuer(testSecret, fixedNow)
	token, _, _ := issuer.Issue(7, "admin@example.com")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})

	claims, err := issuer.FromRequest(req)

	if err != nil || claims.AdminID != 7 {
		t.Errorf("claims = %+v, err = %v, want id 7", claims, err)
	}
}

func TestIssuer_FromRequestWithoutCookieIsRefused(t *testing.T) {
	_, err := newIssuer(testSecret, fixedNow).FromRequest(httptest.NewRequest(http.MethodGet, "/", nil))

	if err != auth.ErrTokenInvalid {
		t.Errorf("err = %v, want ErrTokenInvalid", err)
	}
}

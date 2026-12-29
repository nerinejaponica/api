package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/middleware"
)

var authNow = time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

func newAuthIssuer(secret string, now time.Time) auth.Issuer {
	return auth.NewIssuer(secret, time.Hour, func() time.Time { return now })
}

func serveAuth(issuer auth.Issuer, cookie string, seen *auth.Claims) *httptest.ResponseRecorder {
	handler := middleware.RequireAuth(issuer)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims, ok := middleware.AdminFrom(r.Context()); ok {
			*seen = claims
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/admin/songs", nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestRequireAuth_ValidCookiePassesAndKeepsAdmin(t *testing.T) {
	issuer := newAuthIssuer(strings.Repeat("k", 32), authNow)
	token, _, _ := issuer.Issue(7, "admin@example.com")
	var seen auth.Claims

	rec := serveAuth(issuer, token, &seen)

	if rec.Code != http.StatusNoContent || seen.AdminID != 7 || seen.Email != "admin@example.com" {
		t.Errorf("status = %d, admin = %+v, want 204 and admin 7", rec.Code, seen)
	}
}

func TestRequireAuth_MissingCookieIs401(t *testing.T) {
	var seen auth.Claims

	rec := serveAuth(newAuthIssuer(strings.Repeat("k", 32), authNow), "", &seen)

	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"unauthorized"`) || seen.AdminID != 0 {
		t.Errorf("status = %d, body = %s, want 401 unauthorized and no admin", rec.Code, rec.Body.String())
	}
}

func TestRequireAuth_BrokenCookieIs401(t *testing.T) {
	var seen auth.Claims

	rec := serveAuth(newAuthIssuer(strings.Repeat("k", 32), authNow), "abc.def.ghi", &seen)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestRequireAuth_ExpiredTokenIs401(t *testing.T) {
	secret := strings.Repeat("k", 32)
	token, _, _ := newAuthIssuer(secret, authNow).Issue(7, "admin@example.com")
	var seen auth.Claims

	rec := serveAuth(newAuthIssuer(secret, authNow.Add(2*time.Hour)), token, &seen)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestRequireAuth_TokenOfOtherSecretIs401(t *testing.T) {
	token, _, _ := newAuthIssuer(strings.Repeat("a", 32), authNow).Issue(7, "admin@example.com")
	var seen auth.Claims

	rec := serveAuth(newAuthIssuer(strings.Repeat("b", 32), authNow), token, &seen)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestAdminFrom_WithoutMiddlewareReturnsFalse(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	if _, ok := middleware.AdminFrom(req.Context()); ok {
		t.Error("ok = true, want false when no middleware ran")
	}
}

type brokenSessions struct{}

func (brokenSessions) FromRequest(*http.Request) (auth.Claims, error) {
	return auth.Claims{}, errors.New("db down")
}

func TestRequireAuth_DatabaseErrorIs500AndStopsTheRequest(t *testing.T) {
	handler := middleware.RequireAuth(brokenSessions{})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("handler ran, want the request refused")
	}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/songs", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

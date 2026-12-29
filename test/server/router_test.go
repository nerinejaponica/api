package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/server"
)

var routerSecret = strings.Repeat("k", 32)

type aliveSessions struct{}

func (aliveSessions) GetAdminPasswordChangedAt(context.Context, int64) (*time.Time, error) {
	return nil, nil
}

func newServer(t *testing.T) *server.Server {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://127.0.0.1:1/none")
	t.Setenv("JWT_SECRET", routerSecret)
	t.Setenv("JWT_TTL", "")
	t.Setenv("COOKIE_SECURE", "")
	for _, name := range []string{"R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY", "R2_BUCKET", "R2_PUBLIC_BASE_URL"} {
		t.Setenv(name, "")
	}
	srv, err := server.New(context.Background(), server.WithSessionStore(aliveSessions{}))
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	t.Cleanup(srv.Close)
	return srv
}

func newServerWithStorage(t *testing.T) *server.Server {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://127.0.0.1:1/none")
	t.Setenv("JWT_SECRET", routerSecret)
	t.Setenv("R2_ACCOUNT_ID", "account")
	t.Setenv("R2_ACCESS_KEY_ID", "key-id")
	t.Setenv("R2_SECRET_ACCESS_KEY", strings.Repeat("s", 40))
	t.Setenv("R2_BUCKET", "bucket")
	t.Setenv("R2_PUBLIC_BASE_URL", "https://cdn.example.com")
	srv, err := server.New(context.Background(), server.WithSessionStore(aliveSessions{}))
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	t.Cleanup(srv.Close)
	return srv
}

func send(h http.Handler, method, target, body, cookie string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func validCookie() string {
	token, _, _ := auth.NewIssuer(routerSecret, time.Hour, time.Now).Issue(1, "admin@example.com")
	return token
}

var adminRequests = []struct{ method, path string }{
	{http.MethodGet, "/api/admin/songs"},
	{http.MethodPost, "/api/admin/songs"},
	{http.MethodPut, "/api/admin/songs/1"},
	{http.MethodDelete, "/api/admin/songs/1"},
	{http.MethodPut, "/api/admin/songs/1/lyrics"},
	{http.MethodPut, "/api/admin/songs/1/relations"},
	{http.MethodGet, "/api/admin/literature"},
	{http.MethodPost, "/api/admin/literature"},
	{http.MethodPut, "/api/admin/literature/1/tags"},
	{http.MethodGet, "/api/admin/posts"},
	{http.MethodPost, "/api/admin/posts"},
	{http.MethodPut, "/api/admin/posts/1/tags"},
	{http.MethodPost, "/api/admin/artists"},
	{http.MethodPut, "/api/admin/sources/1"},
	{http.MethodDelete, "/api/admin/tags/1"},
	{http.MethodPut, "/api/admin/settings"},
	{http.MethodPost, "/api/admin/uploads"},
	{http.MethodGet, "/api/admin/does-not-exist"},
}

func TestRouter_EveryAdminRouteNeedsLogin(t *testing.T) {
	srv := newServer(t)

	for _, req := range adminRequests {
		rec := send(srv, req.method, req.path, "", "")
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"unauthorized"`) {
			t.Errorf("%s %s = %d %s, want 401 unauthorized", req.method, req.path, rec.Code, rec.Body.String())
		}
	}
}

func TestRouter_AdminRouteRefusesBrokenCookie(t *testing.T) {
	rec := send(newServer(t), http.MethodGet, "/api/admin/songs", "", "abc.def.ghi")

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestRouter_AdminRouteLetsLoggedInAdminPastAuth(t *testing.T) {
	rec := send(newServer(t), http.MethodPost, "/api/admin/songs", `{`, validCookie())

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 from the handler, not 401 from the middleware", rec.Code)
	}
}

func TestRouter_UploadsAnswer503WhenStorageIsNotSetUp(t *testing.T) {
	rec := send(newServer(t), http.MethodPost, "/api/admin/uploads", `{"kind":"song","content_type":"image/png","size":10}`, validCookie())

	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"storage_disabled"`) {
		t.Errorf("status = %d, body = %s, want 503 storage_disabled", rec.Code, rec.Body.String())
	}
}

func TestRouter_UploadsSignAnUrlWhenStorageIsSetUp(t *testing.T) {
	rec := send(newServerWithStorage(t), http.MethodPost, "/api/admin/uploads", `{"kind":"song","content_type":"image/png","size":10}`, validCookie())

	body := rec.Body.String()
	if rec.Code != http.StatusCreated || !strings.Contains(body, `"upload_url":"https://account.r2.cloudflarestorage.com/bucket/songs/`) ||
		!strings.Contains(body, `"public_url":"https://cdn.example.com/songs/`) {
		t.Errorf("status = %d, body = %s, want 201 with a signed R2 url and a public url", rec.Code, body)
	}
}

func TestRouter_LoginStaysOpen(t *testing.T) {
	rec := send(newServer(t), http.MethodPost, "/api/auth/login", `{}`, "")

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422 from the login handler", rec.Code)
	}
}

func TestRouter_LandingStaysOpen(t *testing.T) {
	rec := send(newServer(t), http.MethodGet, "/", "", "")

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestNew_FailsWhenConfigIsInvalid(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://127.0.0.1:1/none")
	t.Setenv("JWT_SECRET", "")

	if _, err := server.New(context.Background()); err == nil {
		t.Error("err = nil, want an error when JWT_SECRET is empty")
	}
}

func TestNew_FailsWhenDatabaseURLCannotBeParsed(t *testing.T) {
	t.Setenv("DATABASE_URL", "://not a url")
	t.Setenv("JWT_SECRET", routerSecret)

	_, err := server.New(context.Background())

	if err == nil || strings.Contains(err.Error(), "not a url") {
		t.Errorf("err = %v, want a generic error that does not echo the URL", err)
	}
}

func TestRouter_CoverOutsideStorageIsRefusedWhenStorageIsSetUp(t *testing.T) {
	srv := newServerWithStorage(t)
	bodies := map[string]string{
		"/api/admin/songs":      `{"slug":"a","title_ja":"A","cover_url":"https://x.test/a.jpg"}`,
		"/api/admin/literature": `{"slug":"a","title_ja":"A","cover_url":"https://x.test/a.jpg"}`,
		"/api/admin/posts":      `{"slug":"a","title":"A","cover_url":"https://x.test/a.jpg"}`,
	}

	for target, body := range bodies {
		rec := send(srv, http.MethodPost, target, body, validCookie())

		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "cover_url") {
			t.Errorf("%s: status = %d, body = %s, want 422 with cover_url", target, rec.Code, rec.Body.String())
		}
	}
}

func TestRouter_ForgotPasswordAnswers503WhenMailIsNotSetUp(t *testing.T) {
	t.Setenv("MAIL_DRIVER", "")

	rec := send(newServer(t), http.MethodPost, "/api/auth/forgot-password", `{"email":"admin@example.com"}`, "")

	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"mail_disabled"`) {
		t.Errorf("status = %d, body = %s, want 503 mail_disabled", rec.Code, rec.Body.String())
	}
}

func TestNew_BuildsEveryMailDriver(t *testing.T) {
	t.Setenv("RESEND_API_KEY", "key")
	t.Setenv("MAIL_FROM", "cms@example.com")
	t.Setenv("CMS_URL", "https://cms.example.com")
	for _, driver := range []string{"console", "resend"} {
		t.Setenv("MAIL_DRIVER", driver)
		newServer(t)
	}
}

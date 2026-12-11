package landing_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/landing"
)

func TestHandler_ServesHTMLPage(t *testing.T) {
	rec := httptest.NewRecorder()

	landing.Handler(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("content-type = %q, want text/html; charset=utf-8", got)
	}
}

func TestHandler_BodyIsLandingPage(t *testing.T) {
	rec := httptest.NewRecorder()

	landing.Handler(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	body := rec.Body.String()
	if !strings.HasPrefix(body, "<!doctype html>") || !strings.Contains(body, "nerine-japonica-api") {
		t.Errorf("body = %.60q..., want landing page with service name", body)
	}
}

func TestHandler_LinksToHealthEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()

	landing.Handler(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if !strings.Contains(rec.Body.String(), `href="/api/health"`) {
		t.Error("body has no link to /api/health")
	}
}

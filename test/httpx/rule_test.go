package httpx_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/test/fixture"
)

func rules() []httpx.ErrorRule {
	return []httpx.ErrorRule{
		{Err: fixture.ErrMissing, Status: http.StatusNotFound, Code: "not_found", Message: "tidak ada"},
		{Err: fixture.ErrTaken, Status: http.StatusConflict, Code: "slug_taken", Message: "dipakai", Details: map[string]string{"slug": "a"}},
	}
}

func TestWriteError_FirstMatchingRuleAnswers(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteError(rec, httptest.NewRequest(http.MethodGet, "/", nil), fixture.ErrMissing, rules()...)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"code":"not_found"`) {
		t.Errorf("body = %s, want code not_found", rec.Body.String())
	}
}

func TestWriteError_WrappedErrorStillMatches(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteError(rec, httptest.NewRequest(http.MethodGet, "/", nil), fmt.Errorf("save: %w", fixture.ErrTaken), rules()...)

	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rec.Code)
	}
}

func TestWriteError_RuleDetailsAreSent(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteError(rec, httptest.NewRequest(http.MethodGet, "/", nil), fixture.ErrTaken, rules()...)

	if !strings.Contains(rec.Body.String(), `"details":{"slug":"a"}`) {
		t.Errorf("body = %s, want the slug in details", rec.Body.String())
	}
}

func TestWriteError_UnknownErrorIsInternalError(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteError(rec, httptest.NewRequest(http.MethodGet, "/", nil), errors.New("connection lost"), rules()...)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "connection lost") {
		t.Errorf("body = %s, want the error detail kept from the client", rec.Body.String())
	}
}

func TestWriteError_NoRulesIsInternalError(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteError(rec, httptest.NewRequest(http.MethodGet, "/", nil), fixture.ErrMissing)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

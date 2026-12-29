package auth_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/test/fixture"
	"github.com/nerinejaponica/api/test/mock"
)

type sessionBody struct {
	Admin struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
	} `json:"admin"`
}

func newAuthHandler(t *testing.T, secure bool) (http.Handler, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	now := func() time.Time { return fixedNow }
	sessions := auth.NewSessions(auth.NewIssuer(testSecret, 24*time.Hour, now), querier)
	reset := auth.NewResetService(querier, &fakeMailer{}, "https://cms.example.com", now)
	handler := auth.NewHandler(auth.NewLoginService(querier, now), reset, sessions, secure)
	return handler.Routes(), querier
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	return nil
}

func TestHandlerLogin_SetsHardenedCookieAndReturnsAdmin(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().CountLoginAttempts(gomock.Any(), gomock.Any()).Return(int64(0), nil)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), "admin@example.com").Return(loginAdmin(), nil)
	querier.EXPECT().DeleteLoginAttempts(gomock.Any(), gomock.Any()).Return(nil)
	querier.EXPECT().DeleteOldLoginAttempts(gomock.Any(), gomock.Any()).Return(nil)

	rec := fixture.Send(h, http.MethodPost, "/login", `{"email":"Admin@Example.com","password":"`+loginPassword+`"}`)
	cookie := sessionCookie(rec)

	body := fixture.Decode[sessionBody](t, rec)
	if rec.Code != http.StatusOK || body.Admin.ID != 7 || strings.Contains(rec.Body.String(), "password") {
		t.Errorf("status = %d, body = %s, want 200 with id 7 and no password field", rec.Code, rec.Body.String())
	}
	if cookie == nil || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Value == "" {
		t.Errorf("cookie = %+v, want HttpOnly, Secure, SameSite=Lax, Path=/ and a value", cookie)
	}
}

func TestHandlerLogin_CookieNotSecureWhenConfigured(t *testing.T) {
	h, querier := newAuthHandler(t, false)
	querier.EXPECT().CountLoginAttempts(gomock.Any(), gomock.Any()).Return(int64(0), nil)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(loginAdmin(), nil)
	querier.EXPECT().DeleteLoginAttempts(gomock.Any(), gomock.Any()).Return(nil)
	querier.EXPECT().DeleteOldLoginAttempts(gomock.Any(), gomock.Any()).Return(nil)

	rec := fixture.Send(h, http.MethodPost, "/login", `{"email":"admin@example.com","password":"`+loginPassword+`"}`)

	if cookie := sessionCookie(rec); cookie == nil || cookie.Secure {
		t.Errorf("cookie = %+v, want Secure=false", cookie)
	}
}

func TestHandlerLogin_WrongPasswordIs401WithoutCookie(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().CountLoginAttempts(gomock.Any(), gomock.Any()).Return(int64(0), nil)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(loginAdmin(), nil)
	querier.EXPECT().CreateLoginAttempt(gomock.Any(), gomock.Any()).Return(nil)

	rec := fixture.Send(h, http.MethodPost, "/login", `{"email":"admin@example.com","password":"wrong password here"}`)

	if body := fixture.DecodeError(t, rec); rec.Code != http.StatusUnauthorized || body.Error.Code != "invalid_credentials" || sessionCookie(rec) != nil {
		t.Errorf("status = %d, code = %q, cookie = %v, want 401 invalid_credentials and no cookie", rec.Code, body.Error.Code, sessionCookie(rec))
	}
}

func TestHandlerLogin_UnknownEmailAnswersLikeWrongPassword(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().CountLoginAttempts(gomock.Any(), gomock.Any()).Return(int64(0), nil)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(db.AdminUser{}, pgx.ErrNoRows)
	querier.EXPECT().CreateLoginAttempt(gomock.Any(), gomock.Any()).Return(nil)

	rec := fixture.Send(h, http.MethodPost, "/login", `{"email":"nobody@example.com","password":"`+loginPassword+`"}`)

	if body := fixture.DecodeError(t, rec); rec.Code != http.StatusUnauthorized || body.Error.Message != "Email atau password salah." {
		t.Errorf("status = %d, message = %q, want the same 401 as a wrong password", rec.Code, body.Error.Message)
	}
}

func TestHandlerLogin_TooManyAttemptsIs429WithRetryAfter(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().CountLoginAttempts(gomock.Any(), gomock.Any()).Return(int64(auth.MaxLoginFailures), nil)

	rec := fixture.Send(h, http.MethodPost, "/login", `{"email":"admin@example.com","password":"`+loginPassword+`"}`)

	if body := fixture.DecodeError(t, rec); rec.Code != http.StatusTooManyRequests || body.Error.Code != "too_many_attempts" || rec.Header().Get("Retry-After") != "900" {
		t.Errorf("status = %d, code = %q, retry-after = %q, want 429 too_many_attempts 900", rec.Code, body.Error.Code, rec.Header().Get("Retry-After"))
	}
}

func TestHandlerLogin_MissingFieldsAre422(t *testing.T) {
	h, _ := newAuthHandler(t, true)

	rec := fixture.Send(h, http.MethodPost, "/login", `{"email":" ","password":""}`)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || body.Error.Details["email"] == "" || body.Error.Details["password"] == "" {
		t.Errorf("status = %d, details = %v, want 422 on email and password", rec.Code, body.Error.Details)
	}
}

func TestHandlerLogin_HugeFieldsAre422(t *testing.T) {
	h, _ := newAuthHandler(t, true)
	payload := `{"email":"` + strings.Repeat("a", auth.MaxEmailLength) + `@example.com","password":"` + strings.Repeat("p", auth.MaxPasswordBytes+1) + `"}`

	rec := fixture.Send(h, http.MethodPost, "/login", payload)

	body := fixture.DecodeError(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || body.Error.Details["email"] == "" || body.Error.Details["password"] == "" {
		t.Errorf("status = %d, details = %v, want 422 on email and password", rec.Code, body.Error.Details)
	}
}

func TestHandlerLogin_InvalidJSONIs400(t *testing.T) {
	h, _ := newAuthHandler(t, true)

	rec := fixture.Send(h, http.MethodPost, "/login", `{"email":`)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlerLogin_DatabaseErrorIs500(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().CountLoginAttempts(gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db down"))

	rec := fixture.Send(h, http.MethodPost, "/login", `{"email":"admin@example.com","password":"`+loginPassword+`"}`)

	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "db down") {
		t.Errorf("status = %d, body = %s, want 500 without the error text", rec.Code, rec.Body.String())
	}
}

func TestHandlerLogout_ExpiresCookie(t *testing.T) {
	h, _ := newAuthHandler(t, true)

	rec := fixture.Send(h, http.MethodPost, "/logout", "")

	if cookie := sessionCookie(rec); rec.Code != http.StatusNoContent || cookie == nil || cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Errorf("status = %d, cookie = %+v, want 204 and an expired empty cookie", rec.Code, cookie)
	}
}

func TestHandlerMe_ReturnsAdminOfCookie(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().GetAdminPasswordChangedAt(gomock.Any(), int64(7)).Return(nil, nil)
	token, _, _ := newIssuer(testSecret, fixedNow).Issue(7, "admin@example.com")
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if body := fixture.Decode[sessionBody](t, rec); rec.Code != http.StatusOK || body.Admin.ID != 7 || body.Admin.Email != "admin@example.com" {
		t.Errorf("status = %d, body = %+v, want 200 with admin 7", rec.Code, body)
	}
}

func TestHandlerMe_WithoutValidCookieIs401(t *testing.T) {
	h, _ := newAuthHandler(t, true)

	rec := fixture.Send(h, http.MethodGet, "/me", "")

	if body := fixture.DecodeError(t, rec); rec.Code != http.StatusUnauthorized || body.Error.Code != "unauthorized" {
		t.Errorf("status = %d, code = %q, want 401 unauthorized", rec.Code, body.Error.Code)
	}
}

func TestHandlerForgotPassword_KnownEmailIs204(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), "admin@example.com").Return(loginAdmin(), nil)
	querier.EXPECT().SavePasswordResetToken(gomock.Any(), gomock.Any()).Return(int64(1), nil)

	rec := fixture.Send(h, http.MethodPost, "/forgot-password", `{"email":" Admin@Example.com "}`)

	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("status = %d, body = %s, want an empty 204", rec.Code, rec.Body.String())
	}
}

func TestHandlerForgotPassword_UnknownEmailIsTheSame204(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(db.AdminUser{}, pgx.ErrNoRows)

	rec := fixture.Send(h, http.MethodPost, "/forgot-password", `{"email":"nobody@example.com"}`)

	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("status = %d, body = %s, want an empty 204", rec.Code, rec.Body.String())
	}
}

func TestHandlerForgotPassword_BadEmailIs422(t *testing.T) {
	h, _ := newAuthHandler(t, true)

	rec := fixture.Send(h, http.MethodPost, "/forgot-password", `{"email":"not an address"}`)

	if body := fixture.DecodeError(t, rec); rec.Code != http.StatusUnprocessableEntity || body.Error.Details["email"] == "" {
		t.Errorf("status = %d, details = %v, want 422 on email", rec.Code, body.Error.Details)
	}
}

func TestHandlerResetPassword_Is204(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().ResetAdminPassword(gomock.Any(), gomock.Any()).Return("admin@example.com", nil)
	querier.EXPECT().DeleteLoginAttempts(gomock.Any(), "admin@example.com").Return(nil)

	rec := fixture.Send(h, http.MethodPost, "/reset-password", `{"token":"abc","password":"a brand new password"}`)

	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, body = %s, want 204", rec.Code, rec.Body.String())
	}
}

func TestHandlerResetPassword_DeadTokenIs400(t *testing.T) {
	h, querier := newAuthHandler(t, true)
	querier.EXPECT().ResetAdminPassword(gomock.Any(), gomock.Any()).Return("", pgx.ErrNoRows)

	rec := fixture.Send(h, http.MethodPost, "/reset-password", `{"token":"abc","password":"a brand new password"}`)

	if body := fixture.DecodeError(t, rec); rec.Code != http.StatusBadRequest || body.Error.Code != "invalid_reset_link" {
		t.Errorf("status = %d, code = %q, want 400 invalid_reset_link", rec.Code, body.Error.Code)
	}
}

func TestHandlerResetPassword_ShortPasswordIs422(t *testing.T) {
	h, _ := newAuthHandler(t, true)

	rec := fixture.Send(h, http.MethodPost, "/reset-password", `{"token":"abc","password":"short"}`)

	if body := fixture.DecodeError(t, rec); rec.Code != http.StatusUnprocessableEntity || body.Error.Details["password"] == "" {
		t.Errorf("status = %d, details = %v, want 422 on password", rec.Code, body.Error.Details)
	}
}

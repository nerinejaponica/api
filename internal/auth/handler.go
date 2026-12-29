package auth

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/httpx"
)

// LoginRequest IS THE BODY OF POST /login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Normalize TRIMS THE EMAIL, THE PASSWORD IS KEPT AS TYPED
func (r *LoginRequest) Normalize() {
	r.Email = strings.TrimSpace(r.Email)
}

// Validate ONLY CHECKS THAT BOTH FIELDS EXIST AND ARE NOT HUGE, IT NEVER JUDGES THEIR CONTENT
func (r *LoginRequest) Validate() map[string]string {
	errs := map[string]string{}
	switch {
	case r.Email == "":
		errs["email"] = constant.MsgFieldRequired
	case utf8.RuneCountInString(r.Email) > MaxEmailLength:
		errs["email"] = constant.MsgEmailTooLong
	}
	switch {
	case r.Password == "":
		errs["password"] = constant.MsgFieldRequired
	case len(r.Password) > MaxPasswordBytes:
		errs["password"] = constant.MsgPasswordTooLong
	}
	return errs
}

// ForgotPasswordRequest IS THE BODY OF POST /forgot-password
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

// Normalize TRIMS AND LOWERCASES THE EMAIL
func (r *ForgotPasswordRequest) Normalize() {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

// Validate CHECKS THAT THE EMAIL IS A PLAIN ADDRESS OF A SANE LENGTH
func (r *ForgotPasswordRequest) Validate() map[string]string {
	errs := map[string]string{}
	_, err := NormalizeEmail(r.Email)
	switch {
	case r.Email == "":
		errs["email"] = constant.MsgFieldRequired
	case utf8.RuneCountInString(r.Email) > MaxEmailLength:
		errs["email"] = constant.MsgEmailTooLong
	case err != nil:
		errs["email"] = constant.MsgEmailInvalid
	}
	return errs
}

// ResetPasswordRequest IS THE BODY OF POST /reset-password
type ResetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// Normalize TRIMS THE TOKEN, THE PASSWORD IS KEPT AS TYPED
func (r *ResetPasswordRequest) Normalize() {
	r.Token = strings.TrimSpace(r.Token)
}

// Validate CHECKS THE TOKEN EXISTS AND THE NEW PASSWORD HAS A LENGTH bcrypt ACCEPTS
func (r *ResetPasswordRequest) Validate() map[string]string {
	errs := map[string]string{}
	switch {
	case r.Token == "":
		errs["token"] = constant.MsgFieldRequired
	case len(r.Token) > maxResetTokenLength:
		errs["token"] = constant.MsgResetLinkInvalid
	}
	switch {
	case r.Password == "":
		errs["password"] = constant.MsgFieldRequired
	case utf8.RuneCountInString(r.Password) < MinPasswordLength:
		errs["password"] = constant.MsgAdminPasswordTooShort
	case len(r.Password) > MaxPasswordBytes:
		errs["password"] = constant.MsgPasswordTooLong
	}
	return errs
}

// AdminResponse IS WHAT THE CLIENT MAY KNOW ABOUT AN ADMIN, NEVER THE PASSWORD HASH
type AdminResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

type sessionResponse struct {
	Admin AdminResponse `json:"admin"`
}

var (
	tooManyRule      = httpx.ErrorRule{Err: ErrTooManyAttempts, Status: http.StatusTooManyRequests, Code: constant.CodeTooManyAttempts, Message: constant.MsgLoginTooMany}
	mailDisabledRule = httpx.ErrorRule{Err: ErrMailDisabled, Status: http.StatusServiceUnavailable, Code: constant.CodeMailDisabled, Message: constant.MsgMailDisabled}
	resetLinkRule    = httpx.ErrorRule{Err: ErrResetLinkInvalid, Status: http.StatusBadRequest, Code: constant.CodeInvalidResetLink, Message: constant.MsgResetLinkInvalid}
	invalidRule      = httpx.ErrorRule{Err: ErrInvalidCredentials, Status: http.StatusUnauthorized, Code: constant.CodeInvalidCredentials, Message: constant.MsgLoginInvalid}
)

// Handler SERVES LOGIN, LOGOUT, THE CURRENT ADMIN AND THE PASSWORD RESET
type Handler struct {
	login        LoginService
	reset        ResetService
	sessions     Sessions
	cookieSecure bool
}

func NewHandler(login LoginService, reset ResetService, sessions Sessions, cookieSecure bool) Handler {
	return Handler{login: login, reset: reset, sessions: sessions, cookieSecure: cookieSecure}
}

func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/login", h.postLogin)
	r.Post("/logout", h.postLogout)
	r.Get("/me", h.getMe)
	r.Post("/forgot-password", h.postForgotPassword)
	r.Post("/reset-password", h.postResetPassword)
	return r
}

func (h Handler) postLogin(w http.ResponseWriter, r *http.Request) {
	// DECODE AND CHECK THE BODY
	req, ok := httpx.DecodeSave[LoginRequest](w, r)
	if !ok || httpx.Invalid(w, constant.MsgLoginRequestFailed, req.Validate()) {
		return
	}

	// CHECK EMAIL AND PASSWORD
	admin, err := h.login.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrTooManyAttempts) {
			w.Header().Set("Retry-After", strconv.Itoa(int(LoginWindow/time.Second)))
		}
		httpx.WriteError(w, r, err, tooManyRule, invalidRule)
		return
	}

	// SIGN THE TOKEN AND PUT IT IN THE COOKIE
	token, expires, err := h.sessions.Issue(admin.ID, admin.Email)
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	http.SetCookie(w, h.cookie(token, expires))
	httpx.JSON(w, http.StatusOK, toSession(admin))
}

func (h Handler) postLogout(w http.ResponseWriter, r *http.Request) {
	// EXPIRE THE COOKIE, THE TOKEN ITSELF CANNOT BE REVOKED AND DIES AT ITS EXPIRY
	expired := h.cookie("", time.Unix(0, 0))
	expired.MaxAge = -1
	http.SetCookie(w, expired)
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) getMe(w http.ResponseWriter, r *http.Request) {
	claims, err := h.sessions.FromRequest(r)
	if errors.Is(err, ErrTokenInvalid) {
		httpx.Error(w, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MsgNotLoggedIn, nil)
		return
	}
	if err != nil {
		httpx.InternalError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, sessionResponse{Admin: AdminResponse{ID: claims.AdminID, Email: claims.Email}})
}

func (h Handler) postForgotPassword(w http.ResponseWriter, r *http.Request) {
	// DECODE AND CHECK THE BODY
	req, ok := httpx.DecodeSave[ForgotPasswordRequest](w, r)
	if !ok || httpx.Invalid(w, constant.MsgForgotRequestFailed, req.Validate()) {
		return
	}

	// SEND THE LINK, THE ANSWER IS THE SAME WHETHER THE EMAIL EXISTS OR NOT
	if err := h.reset.Request(r.Context(), req.Email); err != nil {
		httpx.WriteError(w, r, err, mailDisabledRule)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) postResetPassword(w http.ResponseWriter, r *http.Request) {
	// DECODE AND CHECK THE BODY
	req, ok := httpx.DecodeSave[ResetPasswordRequest](w, r)
	if !ok || httpx.Invalid(w, constant.MsgResetRequestFailed, req.Validate()) {
		return
	}

	// SET THE NEW PASSWORD
	if err := h.reset.Reset(r.Context(), req.Token, req.Password); err != nil {
		httpx.WriteError(w, r, err, resetLinkRule)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) cookie(value string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	}
}

func toSession(admin db.AdminUser) sessionResponse {
	return sessionResponse{Admin: AdminResponse{ID: admin.ID, Email: admin.Email}}
}

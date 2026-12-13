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
	if r.Email == "" {
		errs["email"] = constant.MsgFieldRequired
	} else if utf8.RuneCountInString(r.Email) > MaxEmailLength {
		errs["email"] = constant.MsgEmailTooLong
	}
	if r.Password == "" {
		errs["password"] = constant.MsgFieldRequired
	} else if len(r.Password) > MaxPasswordBytes {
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
	tooManyRule = httpx.ErrorRule{Err: ErrTooManyAttempts, Status: http.StatusTooManyRequests, Code: constant.CodeTooManyAttempts, Message: constant.MsgLoginTooMany}
	invalidRule = httpx.ErrorRule{Err: ErrInvalidCredentials, Status: http.StatusUnauthorized, Code: constant.CodeInvalidCredentials, Message: constant.MsgLoginInvalid}
)

// Handler SERVES LOGIN, LOGOUT AND THE CURRENT ADMIN
type Handler struct {
	login        LoginService
	issuer       Issuer
	cookieSecure bool
}

func NewHandler(login LoginService, issuer Issuer, cookieSecure bool) Handler {
	return Handler{login: login, issuer: issuer, cookieSecure: cookieSecure}
}

func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/login", h.postLogin)
	r.Post("/logout", h.postLogout)
	r.Get("/me", h.getMe)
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
	token, expires, err := h.issuer.Issue(admin.ID, admin.Email)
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
	claims, err := h.issuer.FromRequest(r)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MsgNotLoggedIn, nil)
		return
	}
	httpx.JSON(w, http.StatusOK, sessionResponse{Admin: AdminResponse{ID: claims.AdminID, Email: claims.Email}})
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

package middleware

import (
	"context"
	"net/http"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
)

type adminKey struct{}

// RequireAuth LETS ONLY REQUESTS WITH A VALID LOGIN COOKIE THROUGH AND KEEPS THE ADMIN IN THE REQUEST CONTEXT
func RequireAuth(issuer auth.Issuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// READ AND CHECK THE TOKEN OF THE COOKIE
			claims, err := issuer.FromRequest(r)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MsgNotLoggedIn, nil)
				return
			}
			// PASS THE ADMIN TO THE HANDLER
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), adminKey{}, claims)))
		})
	}
}

// AdminFrom RETURNS THE ADMIN THAT RequireAuth LET THROUGH
func AdminFrom(ctx context.Context) (auth.Claims, bool) {
	claims, ok := ctx.Value(adminKey{}).(auth.Claims)
	return claims, ok
}

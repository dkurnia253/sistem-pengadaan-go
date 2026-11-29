package middleware

import (
	"context"
	"net/http"
	"time"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/service"
)

const SessionCookieName = "cdt_session"

type contextKey string

const (
	ctxUserKey        contextKey = "auth_user"
	ctxPermissionsKey contextKey = "auth_permissions"
)

// AuthMiddleware loads the authenticated user and effective permissions from the session cookie.
type AuthMiddleware struct {
	auth         *service.AuthService
	isProduction bool
}

// NewAuthMiddleware creates an AuthMiddleware.
func NewAuthMiddleware(auth *service.AuthService, isProduction bool) *AuthMiddleware {
	return &AuthMiddleware{auth: auth, isProduction: isProduction}
}

// RequireAuth enforces a valid session cookie and redirects unauthenticated requests to /login.
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, perms, err := m.auth.AuthenticateSession(r.Context(), cookie.Value)
		if err != nil {
			m.ClearSessionCookie(w)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), ctxUserKey, user)
		ctx = context.WithValue(ctx, ctxPermissionsKey, perms)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// SetSessionCookie writes a secure HttpOnly session cookie.
func (m *AuthMiddleware) SetSessionCookie(w http.ResponseWriter, rawToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   m.isProduction,
		MaxAge:   86400,
	})
}

// ClearSessionCookie expires the session cookie.
func (m *AuthMiddleware) ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   m.isProduction,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0).UTC(),
	})
}

// CurrentUser extracts the authenticated user from request context.
func CurrentUser(ctx context.Context) *domain.User {
	u, _ := ctx.Value(ctxUserKey).(*domain.User)
	return u
}

// CurrentPermissions extracts effective module permissions from request context.
func CurrentPermissions(ctx context.Context) map[string]domain.PermissionSet {
	p, _ := ctx.Value(ctxPermissionsKey).(map[string]domain.PermissionSet)
	return p
}

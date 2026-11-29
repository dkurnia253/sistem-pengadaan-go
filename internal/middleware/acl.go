package middleware

import (
	"net/http"

	"sistem-pengadaan-go/internal/domain"
)

// RequireSuperadmin restricts access strictly to users with role SUPERADMIN.
func RequireSuperadmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := CurrentUser(r.Context())
		if !user.IsSuperadmin() {
			http.Error(w, "403 Forbidden: hanya SUPERADMIN yang diizinkan mengakses halaman ini", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequirePermission enforces module + action ACL checks on backend routes.
func RequirePermission(moduleCode, action string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := CurrentUser(r.Context())
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if user.IsSuperadmin() {
			next.ServeHTTP(w, r)
			return
		}
		perms := CurrentPermissions(r.Context())
		if ps, ok := perms[moduleCode]; ok && ps.Allows(action) {
			next.ServeHTTP(w, r)
			return
		}
		http.Error(w, "403 Forbidden: Anda tidak memiliki izin untuk aksi ini", http.StatusForbidden)
	})
}

func RequireAnyPermission(moduleCode string, actions []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := CurrentUser(r.Context())
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		perms := CurrentPermissions(r.Context())
		for _, action := range actions {
			if HasPermission(user, perms, moduleCode, action) {
				next.ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, "403 Forbidden: Anda tidak memiliki izin untuk aksi ini", http.StatusForbidden)
	})
}

// HasPermission is a helper for handlers/templates to check ACL.
func HasPermission(user *domain.User, perms map[string]domain.PermissionSet, moduleCode, action string) bool {
	if user == nil {
		return false
	}
	if user.IsSuperadmin() {
		return true
	}
	ps, ok := perms[moduleCode]
	return ok && ps.Allows(action)
}

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequireAuthRedirectsWithoutSessionCookie(t *testing.T) {
	middleware := NewAuthMiddleware(nil, false)
	nextCalled := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	middleware.RequireAuth(next).ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect status %d, got %d", http.StatusSeeOther, response.Code)
	}
	if got := response.Header().Get("Location"); got != "/login" {
		t.Fatalf("expected redirect to /login, got %q", got)
	}
	if nextCalled {
		t.Fatal("protected handler ran without a session cookie")
	}
}

func TestClearSessionCookieExpiresMatchingPath(t *testing.T) {
	middleware := NewAuthMiddleware(nil, false)
	response := httptest.NewRecorder()
	middleware.ClearSessionCookie(response)

	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one cookie, got %d", len(cookies))
	}

	cookie := cookies[0]
	if cookie.Name != SessionCookieName || cookie.Path != "/" || cookie.MaxAge != -1 {
		t.Fatalf("unexpected cleared cookie: %+v", cookie)
	}
	if cookie.Expires.IsZero() || cookie.Expires.After(time.Now()) {
		t.Fatalf("expected cookie expiry in the past, got %v", cookie.Expires)
	}
}

func TestSetSessionCookieUsesSecureSessionAttributes(t *testing.T) {
	middleware := NewAuthMiddleware(nil, true)
	response := httptest.NewRecorder()
	middleware.SetSessionCookie(response, "rotated-token")

	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one cookie, got %d", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != SessionCookieName ||
		cookie.Value != "rotated-token" ||
		!cookie.HttpOnly ||
		!cookie.Secure ||
		cookie.SameSite != http.SameSiteLaxMode ||
		cookie.Path != "/" ||
		cookie.MaxAge != 86400 ||
		cookie.Expires.IsZero() {
		t.Fatalf("unexpected session cookie attributes: %+v", cookie)
	}
}

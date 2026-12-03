package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestLoginRateLimiterBlocksAfterConfiguredFailures(t *testing.T) {
	limiter := NewLoginRateLimiter(5, 15*time.Minute)
	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Username atau password salah.", http.StatusUnauthorized)
	}))

	for attempt := 1; attempt <= 5; attempt++ {
		response := performLoginAttempt(handler, "192.0.2.1:1234", "kasir")
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected status %d, got %d", attempt, http.StatusUnauthorized, response.Code)
		}
	}

	blocked := performLoginAttempt(handler, "192.0.2.1:1234", "kasir")
	if blocked.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d after failed-attempt limit, got %d", http.StatusTooManyRequests, blocked.Code)
	}
	if blocked.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header for blocked login")
	}

	differentIP := performLoginAttempt(handler, "192.0.2.2:1234", "kasir")
	if differentIP.Code != http.StatusUnauthorized {
		t.Fatalf("expected a separate IP bucket, got status %d", differentIP.Code)
	}
	differentUsername := performLoginAttempt(handler, "192.0.2.1:1234", "admin")
	if differentUsername.Code != http.StatusUnauthorized {
		t.Fatalf("expected a separate username bucket, got status %d", differentUsername.Code)
	}
}

func performLoginAttempt(handler http.Handler, remoteAddr, username string) *httptest.ResponseRecorder {
	body := url.Values{"username": {username}, "password": {"wrong"}}.Encode()
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	request.RemoteAddr = remoteAddr
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestLoginRateLimiterClearsFailuresAfterSuccessfulLogin(t *testing.T) {
	limiter := NewLoginRateLimiter(2, time.Minute)
	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("password") == "valid" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Error(w, "failed", http.StatusUnauthorized)
	}))
	remoteAddr := "192.0.2.10:4321"

	if response := performLoginAttempt(handler, remoteAddr, "kasir"); response.Code != http.StatusUnauthorized {
		t.Fatalf("expected first attempt to fail with 401, got %d", response.Code)
	}

	body := url.Values{"username": {"kasir"}, "password": {"valid"}}.Encode()
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	request.RemoteAddr = remoteAddr
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("expected successful login status %d, got %d", http.StatusSeeOther, response.Code)
	}

	for attempt := 1; attempt <= 2; attempt++ {
		response = performLoginAttempt(handler, remoteAddr, "kasir")
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("failure %d after reset: expected 401, got %d", attempt, response.Code)
		}
	}
	if response = performLoginAttempt(handler, remoteAddr, "kasir"); response.Code != http.StatusTooManyRequests {
		t.Fatalf("expected attempts to block after new failures, got %d", response.Code)
	}
}

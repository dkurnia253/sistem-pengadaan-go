package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCSRFProtectionRejectsMissingAndInvalidTokens(t *testing.T) {
	validCookieToken, err := randomURLToken(32)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		formToken  string
		origin     string
		wantStatus int
	}{
		{name: "missing token", origin: "https://app.example", wantStatus: http.StatusForbidden},
		{name: "wrong token", formToken: "wrong", origin: "https://app.example", wantStatus: http.StatusForbidden},
		{name: "wrong origin", formToken: validCookieToken, origin: "https://attacker.example", wantStatus: http.StatusForbidden},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := loginCSRFRequest(test.formToken, test.origin, validCookieToken)
			response := httptest.NewRecorder()
			nextCalled := false
			handler := CSRFProtection("https://app.example", false, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusNoContent)
			}))

			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("expected status %d, got %d", test.wantStatus, response.Code)
			}
			if nextCalled {
				t.Fatal("request passed CSRF validation unexpectedly")
			}
		})
	}
}

func TestCSRFProtectionAcceptsValidLoginToken(t *testing.T) {
	token, err := randomURLToken(32)
	if err != nil {
		t.Fatal(err)
	}
	request := loginCSRFRequest(token, "https://app.example", token)
	response := httptest.NewRecorder()
	handler := CSRFProtection("https://app.example", false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if CurrentCSRFToken(r) != token {
			t.Errorf("expected CSRF token in request context")
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, response.Code)
	}
}

func TestSecurityHeadersSetNonceAndFrameProtection(t *testing.T) {
	response := httptest.NewRecorder()
	SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	csp := response.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "https://cdn.tailwindcss.com") ||
		!strings.Contains(csp, "'nonce-") ||
		!strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("unexpected Content-Security-Policy: %q", csp)
	}
	if response.Header().Get("X-Content-Type-Options") != "nosniff" ||
		response.Header().Get("X-Frame-Options") != "DENY" ||
		response.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Fatal("expected security response headers")
	}
}

func TestSameOriginNormalizesDefaultPortsAndIPv6(t *testing.T) {
	if !sameOrigin("https://[::1]:443", "https://[::1]") {
		t.Fatal("expected equivalent IPv6 origins to match")
	}
	if sameOrigin("https://app.example", "null") {
		t.Fatal("opaque origins must not match")
	}
}

func loginCSRFRequest(formToken, origin, cookieToken string) *http.Request {
	form := url.Values{}
	if formToken != "" {
		form.Set(csrfFormField, formToken)
	}
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Origin", origin)
	request.AddCookie(&http.Cookie{Name: loginCSRFCookieName, Value: cookieToken})
	return request
}

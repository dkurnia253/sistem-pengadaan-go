package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	csrfFormField       = "_csrf"
	csrfHeaderName      = "X-CSRF-Token"
	loginCSRFCookieName = "cdt_login_csrf"
	hostLoginCSRFCookie = "__Host-cdt_login_csrf"
	loginCSRFCookieTTL  = 15 * time.Minute
)

type securityContextKey string

const (
	csrfTokenContextKey securityContextKey = "csrf_token"
	cspNonceContextKey  securityContextKey = "csp_nonce"
)

// SecurityHeaders adds response headers and a per-response nonce for inline scripts.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, err := randomURLToken(18)
		if err != nil {
			http.Error(w, "gagal menyiapkan respons aman", http.StatusInternalServerError)
			return
		}

		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", fmt.Sprintf(
			"default-src 'self'; base-uri 'self'; object-src 'none'; frame-ancestors 'none'; form-action 'self'; "+
				"script-src 'self' https://cdn.tailwindcss.com 'unsafe-eval' 'nonce-%s'; "+
				"style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'",
			nonce,
		))

		ctx := contextWithCSPNonce(r, nonce)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// CSRFProtection validates Origin and a session-bound token on state-changing requests.
func CSRFProtection(publicOrigin string, secureCookie bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/login" {
			token, err := ensureLoginCSRFCookie(w, r, secureCookie)
			if err != nil {
				http.Error(w, "gagal menyiapkan formulir login", http.StatusInternalServerError)
				return
			}
			next.ServeHTTP(w, r.WithContext(contextWithCSRFToken(r, token)))
			return
		}

		if !isStateChangingMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		if !requestOriginMatches(r, publicOrigin) {
			http.Error(w, "permintaan tidak valid", http.StatusForbidden)
			return
		}

		expected, err := expectedCSRFToken(r, secureCookie)
		if err != nil || expected == "" {
			http.Error(w, "permintaan tidak valid", http.StatusForbidden)
			return
		}
		provided, err := requestCSRFToken(r)
		if err != nil || !secureTokenEqual(expected, provided) {
			http.Error(w, "permintaan tidak valid", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r.WithContext(contextWithCSRFToken(r, expected)))
	})
}

// CSRFTokenForSession derives an unpredictable, stable token bound to a session ID.
func CSRFTokenForSession(sessionID string) string {
	if sessionID == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(sessionID))
	_, _ = mac.Write([]byte("sistem-pengadaan-go:csrf:v1"))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// CurrentCSRFToken returns the token available to server-rendered forms and page metadata.
func CurrentCSRFToken(r *http.Request) string {
	token, _ := r.Context().Value(csrfTokenContextKey).(string)
	return token
}

// CurrentCSPNonce returns the nonce assigned by SecurityHeaders.
func CurrentCSPNonce(r *http.Request) string {
	nonce, _ := r.Context().Value(cspNonceContextKey).(string)
	return nonce
}

// ClearLoginCSRFCookie expires the short-lived pre-authentication CSRF cookie.
func ClearLoginCSRFCookie(w http.ResponseWriter, secureCookie bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     loginCSRFCookieNameFor(secureCookie),
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0).UTC(),
	})
}

func contextWithCSRFToken(r *http.Request, token string) context.Context {
	return context.WithValue(r.Context(), csrfTokenContextKey, token)
}

func contextWithCSPNonce(r *http.Request, nonce string) context.Context {
	return context.WithValue(r.Context(), cspNonceContextKey, nonce)
}

func ensureLoginCSRFCookie(w http.ResponseWriter, r *http.Request, secureCookie bool) (string, error) {
	name := loginCSRFCookieNameFor(secureCookie)
	if cookie, err := r.Cookie(name); err == nil && validURLToken(cookie.Value, 32) {
		return cookie.Value, nil
	}

	token, err := randomURLToken(32)
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(loginCSRFCookieTTL.Seconds()),
		Expires:  time.Now().Add(loginCSRFCookieTTL),
	})
	return token, nil
}

func expectedCSRFToken(r *http.Request, secureCookie bool) (string, error) {
	if r.URL.Path == "/login" {
		cookie, err := r.Cookie(loginCSRFCookieNameFor(secureCookie))
		if err != nil || !validURLToken(cookie.Value, 32) {
			return "", err
		}
		return cookie.Value, nil
	}
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		return "", err
	}
	return CSRFTokenForSession(cookie.Value), nil
}

func requestCSRFToken(r *http.Request) (string, error) {
	if token := r.Header.Get(csrfHeaderName); token != "" {
		return token, nil
	}

	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	var err error
	if strings.HasPrefix(contentType, "multipart/form-data") {
		err = r.ParseMultipartForm(32 << 20)
	} else {
		err = r.ParseForm()
	}
	if err != nil {
		return "", err
	}
	return r.FormValue(csrfFormField), nil
}

func requestOriginMatches(r *http.Request, publicOrigin string) bool {
	expected := publicOrigin
	if expected == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		expected = scheme + "://" + r.Host
	}
	return sameOrigin(expected, r.Header.Get("Origin"))
}

func sameOrigin(expected, actual string) bool {
	expectedURL, err := parseOrigin(expected)
	if err != nil {
		return false
	}
	actualURL, err := parseOrigin(actual)
	if err != nil {
		return false
	}
	return expectedURL == actualURL
}

func parseOrigin(raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		(parsed.Path != "" && parsed.Path != "/") ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("invalid origin")
	}
	scheme := strings.ToLower(parsed.Scheme)
	hostname := strings.ToLower(parsed.Hostname())
	host := hostname
	port := parsed.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}
	if port != "" {
		host = net.JoinHostPort(hostname, port)
	} else if strings.Contains(hostname, ":") {
		host = "[" + hostname + "]"
	}
	return scheme + "://" + host, nil
}

func isStateChangingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func secureTokenEqual(expected, provided string) bool {
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}

func loginCSRFCookieNameFor(secureCookie bool) string {
	if secureCookie {
		return hostLoginCSRFCookie
	}
	return loginCSRFCookieName
}

func randomURLToken(size int) (string, error) {
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("generate security token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func validURLToken(value string, decodedSize int) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	return err == nil && len(decoded) == decodedSize
}

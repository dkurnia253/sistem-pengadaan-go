package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/middleware"
)

func TestFormatIDRUsesExactHalfUpRounding(t *testing.T) {
	tests := []struct {
		amount string
		want   string
	}{
		{"1234567.49", "Rp 1.234.567"},
		{"1234567.50", "Rp 1.234.568"},
		{"-1.50", "-Rp 2"},
		{"9007199254740993.50", "Rp 9.007.199.254.740.994"},
	}
	for _, test := range tests {
		t.Run(test.amount, func(t *testing.T) {
			got := formatIDR(decimal.RequireFromString(test.amount))
			if got != test.want {
				t.Fatalf("formatIDR(%s) = %q, want %q", test.amount, got, test.want)
			}
		})
	}
}

func TestNewRendererParsesEmbeddedTemplates(t *testing.T) {
	if _, err := NewRenderer(); err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
}

func TestRenderLoginIncludesCSRFTokenAndCSPNonce(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	login := middleware.SecurityHeaders(middleware.CSRFProtection("", false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		renderer.RenderLogin(w, r, http.StatusOK, map[string]any{})
	})))
	response := httptest.NewRecorder()
	login.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/login", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected login CSRF cookie, got %d cookies", len(cookies))
	}
	if !strings.Contains(response.Body.String(), `name="_csrf" value="`+cookies[0].Value+`"`) {
		t.Fatal("login form did not contain the CSRF token from its cookie")
	}
	if !strings.Contains(response.Body.String(), `nonce="`) ||
		!strings.Contains(response.Header().Get("Content-Security-Policy"), "'nonce-") {
		t.Fatal("login page did not include its CSP nonce")
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("login page must not be cached")
	}
}

func TestDisplayNameFallsBackToUsername(t *testing.T) {
	for _, fullName := range []string{"", "   "} {
		got := displayName(&domain.User{Username: "procurement.user", FullName: fullName})
		if got != "procurement.user" {
			t.Errorf("displayName(%q) = %q, want username fallback", fullName, got)
		}
	}
	if got := displayName(&domain.User{Username: "login", FullName: "  Nama Lengkap  "}); got != "Nama Lengkap" {
		t.Fatalf("displayName() = %q, want trimmed full name", got)
	}
}

func TestDisplayInitials(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"  Deltakilo   Putra  ", "DP"},
		{"Deltakilo", "D"},
		{"", ""},
	}
	for _, test := range tests {
		if got := displayInitials(test.name); got != test.want {
			t.Errorf("displayInitials(%q) = %q, want %q", test.name, got, test.want)
		}
	}
	if got := displayInitials("Élodie Öztürk"); got != "ÉÖ" {
		t.Fatalf("displayInitials() = %q, want %q", got, "ÉÖ")
	}
	user := &domain.User{Username: "procurement.user"}
	if got := displayInitials(displayName(user)); got != "P" {
		t.Fatalf("username fallback initials = %q, want %q", got, "P")
	}
}

func TestRedirectWithMsgPreservesExistingQuery(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/submit", nil)

	redirectWithMsg(
		recorder,
		request,
		"/warehouse/receive-notes/create?po_id=42",
		"error",
		"Gagal membuat RN",
	)

	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	location, err := url.Parse(recorder.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse redirect location: %v", err)
	}
	if got := location.Query().Get("po_id"); got != "42" {
		t.Fatalf("po_id = %q, want %q", got, "42")
	}
	if got := location.Query().Get("error"); got != "Gagal membuat RN" {
		t.Fatalf("error = %q, want %q", got, "Gagal membuat RN")
	}
}

package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"sistem-pengadaan-go/internal/domain"
)

func TestNewRendererParsesEmbeddedTemplates(t *testing.T) {
	if _, err := NewRenderer(); err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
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

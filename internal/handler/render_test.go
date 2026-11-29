package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestNewRendererParsesEmbeddedTemplates(t *testing.T) {
	if _, err := NewRenderer(); err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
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

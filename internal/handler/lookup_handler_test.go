package handler

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLookupQueryMinimumLength(t *testing.T) {
	for _, query := range []string{"", "a", "abc"} {
		t.Run("short_"+query, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/api/lookups?q="+query, nil)
			response := httptest.NewRecorder()
			if _, ok := lookupQuery(response, request); ok {
				t.Fatal("expected query shorter than four characters to skip database search")
			}
			if response.Code != 200 || strings.TrimSpace(response.Body.String()) != "[]" {
				t.Fatalf("unexpected short-query response: code=%d body=%q", response.Code, response.Body.String())
			}
		})
	}

	request := httptest.NewRequest("GET", "/api/lookups?q=abcd", nil)
	response := httptest.NewRecorder()
	if query, ok := lookupQuery(response, request); !ok || query != "abcd" {
		t.Fatalf("expected four-character query to proceed, got query=%q ok=%t", query, ok)
	}
}

func TestLookupQueryRejectsExcessiveLength(t *testing.T) {
	request := httptest.NewRequest("GET", "/api/lookups?q="+strings.Repeat("x", 201), nil)
	response := httptest.NewRecorder()
	if _, ok := lookupQuery(response, request); ok {
		t.Fatal("expected overlong query to be rejected")
	}
	if response.Code != 400 {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
}

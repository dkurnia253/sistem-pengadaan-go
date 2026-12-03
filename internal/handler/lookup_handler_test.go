package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/domain"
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

func TestLookupJSONKeepsNumericCompatibilityAndExactPrice(t *testing.T) {
	response := httptest.NewRecorder()
	writeLookupJSON(response, []domain.LookupOption{{
		ID:        1,
		Label:     "Produk",
		SellPrice: decimal.RequireFromString("9007199254740993.50"),
		BuyPrice:  decimal.RequireFromString("12.34"),
	}})
	var payload []map[string]json.RawMessage
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode lookup JSON: %v", err)
	}
	if len(payload) != 1 {
		t.Fatalf("lookup results = %d, want 1", len(payload))
	}
	if got, want := string(payload[0]["sell_price"]), "9007199254740993.5"; got != want {
		t.Fatalf("sell_price JSON = %s, want numeric value %s", got, want)
	}
	if got, want := string(payload[0]["sell_price_exact"]), `"9007199254740993.50"`; got != want {
		t.Fatalf("sell_price_exact JSON = %s, want %s", got, want)
	}
	if got, want := string(payload[0]["buy_price_exact"]), `"12.34"`; got != want {
		t.Fatalf("buy_price_exact JSON = %s, want %s", got, want)
	}
}

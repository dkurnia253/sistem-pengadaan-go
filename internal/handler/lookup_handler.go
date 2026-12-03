package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"sistem-pengadaan-go/internal/domain"
)

func lookupQuery(w http.ResponseWriter, r *http.Request) (string, bool) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(query) > 200 {
		http.Error(w, "kata pencarian terlalu panjang", http.StatusBadRequest)
		return "", false
	}
	if utf8.RuneCountInString(query) < 4 {
		writeLookupJSON(w, []domain.LookupOption{})
		return "", false
	}
	return query, true
}

func serveLookup(w http.ResponseWriter, r *http.Request, source string, search func(context.Context, string) ([]domain.LookupOption, error)) {
	query, ok := lookupQuery(w, r)
	if !ok {
		return
	}
	options, err := search(r.Context(), query)
	if err != nil {
		log.Printf("%s: %v", source, err)
		http.Error(w, "gagal mencari referensi", http.StatusInternalServerError)
		return
	}
	writeLookupJSON(w, options)
}

func writeLookupJSON(w http.ResponseWriter, options []domain.LookupOption) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if options == nil {
		options = []domain.LookupOption{}
	}
	response := make([]lookupOptionResponse, 0, len(options))
	for _, option := range options {
		item := lookupOptionResponse{
			ID:        option.ID,
			Label:     option.Label,
			SellPrice: json.RawMessage(option.SellPrice.String()),
			BuyPrice:  json.RawMessage(option.BuyPrice.String()),
		}
		if !option.SellPrice.IsZero() {
			item.SellPriceExact = option.SellPrice.StringFixed(2)
		}
		if !option.BuyPrice.IsZero() {
			item.BuyPriceExact = option.BuyPrice.StringFixed(2)
		}
		response = append(response, item)
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("encode lookup response: %v", err)
	}
}

type lookupOptionResponse struct {
	ID             int64           `json:"id"`
	Label          string          `json:"label"`
	SellPrice      json.RawMessage `json:"sell_price"`
	BuyPrice       json.RawMessage `json:"buy_price"`
	SellPriceExact string          `json:"sell_price_exact,omitempty"`
	BuyPriceExact  string          `json:"buy_price_exact,omitempty"`
}

func (h *SalesHandler) LookupCustomers(w http.ResponseWriter, r *http.Request) {
	serveLookup(w, r, "lookup sales customers", h.sales.SearchCustomers)
}

func (h *SalesHandler) LookupProducts(w http.ResponseWriter, r *http.Request) {
	serveLookup(w, r, "lookup sales products", h.sales.SearchProducts)
}

func (h *SalesHandler) LookupDeliverySalesOrders(w http.ResponseWriter, r *http.Request) {
	serveLookup(w, r, "lookup delivery sales orders", h.sales.SearchDeliverySalesOrders)
}

func (h *PurchasingHandler) LookupVendors(w http.ResponseWriter, r *http.Request) {
	serveLookup(w, r, "lookup purchasing vendors", h.purchasing.SearchVendors)
}

func (h *PurchasingHandler) LookupProducts(w http.ResponseWriter, r *http.Request) {
	query, ok := lookupQuery(w, r)
	if !ok {
		return
	}
	vendorID := int64(0)
	if rawVendorID := r.URL.Query().Get("vendor_id"); rawVendorID != "" {
		parsed, err := strconv.ParseInt(rawVendorID, 10, 64)
		if err != nil || parsed < 0 {
			http.Error(w, "vendor tidak valid", http.StatusBadRequest)
			return
		}
		vendorID = parsed
	}
	options, err := h.purchasing.SearchProducts(r.Context(), query, vendorID)
	if err != nil {
		log.Printf("lookup purchasing products: %v", err)
		http.Error(w, "gagal mencari referensi", http.StatusInternalServerError)
		return
	}
	writeLookupJSON(w, options)
}

func (h *PurchasingHandler) LookupActiveSalesOrders(w http.ResponseWriter, r *http.Request) {
	serveLookup(w, r, "lookup PO-linked sales orders", h.purchasing.SearchActiveSalesOrders)
}

func (h *PurchasingHandler) LookupEligiblePurchaseOrders(w http.ResponseWriter, r *http.Request) {
	serveLookup(w, r, "lookup eligible purchase orders", h.purchasing.SearchEligiblePurchaseOrders)
}

func (h *Milestone5Handler) LookupEligibleInvoices(w http.ResponseWriter, r *http.Request) {
	serveLookup(w, r, "lookup eligible invoice sales orders", h.m5.SearchEligibleInvoices)
}

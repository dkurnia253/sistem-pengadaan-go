package handler

import (
	"net/url"
	"testing"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
)

func TestParseAuditDateUsesWIB(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "valid date", input: "2025-01-02"},
		{name: "invalid date", input: "2025-02-30", wantErr: true},
		{name: "wrong format", input: "02-01-2025", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseAuditDate(test.input)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseAuditDate() error = %v, wantErr %t", err, test.wantErr)
			}
			if err == nil && (got.Location().String() != db.WIB().String() || got.Hour() != 0) {
				t.Fatalf("date = %v, want midnight in WIB", got)
			}
		})
	}
}

func TestAuditPageURLPreservesFilters(t *testing.T) {
	start := time.Date(2025, time.January, 2, 0, 0, 0, 0, db.WIB())
	end := time.Date(2025, time.January, 5, 0, 0, 0, 0, db.WIB())
	raw := auditPageURL(domain.AuditLogFilter{
		StartDate: &start, EndDate: &end, UserID: 17,
		Action: "user.updated", Entity: "user",
	}, 3)
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse page URL: %v", err)
	}
	query := parsed.Query()
	want := map[string]string{
		"start_date": "2025-01-02", "end_date": "2025-01-05",
		"user_id": "17", "action": "user.updated", "entity": "user", "page": "3",
	}
	for key, value := range want {
		if got := query.Get(key); got != value {
			t.Errorf("query %q = %q, want %q", key, got, value)
		}
	}
}

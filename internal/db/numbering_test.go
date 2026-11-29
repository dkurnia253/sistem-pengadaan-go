package db

import (
	"testing"
	"time"
)

func TestFormatDocumentNumberMilestone4Prefixes(t *testing.T) {
	date := time.Date(2026, 11, 22, 12, 0, 0, 0, WIB())
	tests := []struct {
		prefix string
		digits int
		want   string
	}{
		{"SO", 4, "SO202611220001"},
		{"DN", 4, "DN202611220001"},
		{"SR", 4, "SR202611220001"},
		{"PR", 4, "PR202611220001"},
		{"INV", 3, "INV20261122001"},
	}
	for _, tt := range tests {
		if got := FormatDocumentNumber(tt.prefix, date, 1, tt.digits); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.prefix, got, tt.want)
		}
	}
}

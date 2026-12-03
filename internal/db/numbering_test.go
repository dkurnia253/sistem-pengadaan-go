package db

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestFormatDocumentNumberByType(t *testing.T) {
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
		{"INV", 4, "INV202611220001"},
		{"INV", 3, "INV20261122001"},
	}
	for _, tt := range tests {
		if got := FormatDocumentNumber(tt.prefix, date, 1, tt.digits); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.prefix, got, tt.want)
		}
	}
}

func TestNextDocumentNumberConcurrent(t *testing.T) {
	const count = 50
	queryer := &concurrentCounterQueryer{values: make(map[string]int)}
	date := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)

	numbers := make([]string, count)
	errors := make(chan error, count)
	var wg sync.WaitGroup
	for i := range count {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			number, err := NextDocumentNumber(context.Background(), queryer, "SO", date)
			if err != nil {
				errors <- err
				return
			}
			numbers[i] = number
		}(i)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Errorf("generate number: %v", err)
	}

	sort.Strings(numbers)
	for i, number := range numbers {
		want := FormatDocumentNumber("SO", date, i+1, 4)
		if number != want {
			t.Fatalf("number[%d] = %q, want %q", i, number, want)
		}
	}
	if got := queryer.calls; got != count {
		t.Fatalf("counter calls = %d, want %d", got, count)
	}
}

func TestNextMasterCodeUsesTypeWidthAndYear(t *testing.T) {
	queryer := &concurrentCounterQueryer{values: make(map[string]int)}

	code, err := NextMasterCode(context.Background(), queryer, "PRD", 2026)
	if err != nil {
		t.Fatalf("NextMasterCode() error = %v", err)
	}
	if code != "PRD20260001" {
		t.Fatalf("NextMasterCode() = %q, want PRD20260001", code)
	}
}

func TestNextDocumentNumberUsesConfiguredInvoiceWidth(t *testing.T) {
	queryer := &concurrentCounterQueryer{values: make(map[string]int)}
	date := time.Date(2026, 12, 2, 1, 0, 0, 0, WIB())

	number, err := NextDocumentNumber(context.Background(), queryer, "INV", date)
	if err != nil {
		t.Fatalf("NextDocumentNumber() error = %v", err)
	}
	if number != "INV202612020001" {
		t.Fatalf("NextDocumentNumber() = %q, want INV202612020001", number)
	}
}

type concurrentCounterQueryer struct {
	mu     sync.Mutex
	values map[string]int
	calls  int
}

func (q *concurrentCounterQueryer) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	q.mu.Lock()
	defer q.mu.Unlock()

	query = strings.Join(strings.Fields(query), " ")
	for _, required := range []string{
		"INSERT INTO cdt.doc_counter",
		"VALUES ($1, $2, 1)",
		"ON CONFLICT (doc_type, period_key)",
		"DO UPDATE SET last_value = doc_counter.last_value + 1",
		"RETURNING last_value",
	} {
		if !strings.Contains(query, required) {
			return counterQueryError{err: errors.New("counter SQL is missing an atomic upsert clause")}
		}
	}
	if len(args) != 2 {
		return counterQueryError{err: errors.New("unexpected counter arguments")}
	}
	docType, typeOK := args[0].(string)
	periodKey, periodOK := args[1].(string)
	if !typeOK || !periodOK {
		return counterQueryError{err: errors.New("counter arguments must be strings")}
	}
	if !((docType == "SO" && periodKey == "20261202") ||
		(docType == "INV" && periodKey == "20261202") ||
		(docType == "PRD" && periodKey == "2026")) {
		return counterQueryError{err: errors.New("unexpected document type or period")}
	}
	q.calls++
	key := docType + "/" + periodKey
	q.values[key]++
	return counterQueryResult{value: q.values[key]}
}

type counterQueryResult struct {
	value int
}

func (r counterQueryResult) Scan(dest ...any) error {
	if len(dest) != 1 {
		return errors.New("expected one scan destination")
	}
	value, ok := dest[0].(*int)
	if !ok {
		return errors.New("scan destination must be *int")
	}
	*value = r.value
	return nil
}

type counterQueryError struct {
	err error
}

func (r counterQueryError) Scan(...any) error {
	return r.err
}

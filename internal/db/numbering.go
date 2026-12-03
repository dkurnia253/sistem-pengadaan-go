package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const counterUpsertSQL = `
	INSERT INTO cdt.doc_counter (doc_type, period_key, last_value)
	VALUES ($1, $2, 1)
	ON CONFLICT (doc_type, period_key)
	DO UPDATE SET last_value = doc_counter.last_value + 1
	RETURNING last_value
`

var serialDigitsByType = map[string]int{
	"SO":  4,
	"SR":  4,
	"INV": 4,
	"PO":  4,
	"PR":  4,
	"RN":  4,
	"DN":  4,
	"PRD": 4,
	"CUS": 4,
	"VND": 4,
}

type counterQueryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

// NextDocumentNumber generates a transaction number inside the caller's transaction.
func NextDocumentNumber(ctx context.Context, tx counterQueryer, docType string, date time.Time) (string, error) {
	serialDigits, ok := serialDigitsByType[docType]
	if !ok {
		return "", fmt.Errorf("unsupported document type %q", docType)
	}
	periodKey := date.In(WIB()).Format("20060102")
	serial, err := nextSequenceValue(ctx, tx, docType, periodKey)
	if err != nil {
		return "", err
	}
	return FormatDocumentNumber(docType, date, serial, serialDigits), nil
}

// FormatDocumentNumber formats a document number without database access.
func FormatDocumentNumber(prefix string, date time.Time, serial, serialDigits int) string {
	periodKey := date.In(WIB()).Format("20060102")
	return fmt.Sprintf("%s%s%0*d", prefix, periodKey, serialDigits, serial)
}

// NextMasterCode generates a master code inside the caller's transaction.
func NextMasterCode(ctx context.Context, tx counterQueryer, docType string, year int) (string, error) {
	serialDigits, ok := serialDigitsByType[docType]
	if !ok {
		return "", fmt.Errorf("unsupported document type %q", docType)
	}
	periodKey := fmt.Sprintf("%04d", year)
	serial, err := nextSequenceValue(ctx, tx, docType, periodKey)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%s%0*d", docType, periodKey, serialDigits, serial), nil
}

func nextSequenceValue(ctx context.Context, tx counterQueryer, docType, periodKey string) (int, error) {
	var lastValue int
	err := tx.QueryRow(ctx, counterUpsertSQL, docType, periodKey).Scan(&lastValue)
	if err != nil {
		return 0, fmt.Errorf("increment document counter (%s/%s): %w", docType, periodKey, err)
	}
	return lastValue, nil
}

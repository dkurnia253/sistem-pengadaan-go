package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// NextDocumentNumber generates a concurrency-safe transaction number (<PREFIX><YYYYMMDD><SERIAL>)
// using SELECT ... FOR UPDATE inside an active transaction.
func NextDocumentNumber(ctx context.Context, tx pgx.Tx, prefix string, date time.Time, serialDigits int) (string, error) {
	periodKey := date.In(WIB()).Format("20060102")
	serial, err := nextSequenceValue(ctx, tx, prefix, periodKey)
	if err != nil {
		return "", err
	}
	return FormatDocumentNumber(prefix, date, serial, serialDigits), nil
}

// FormatDocumentNumber formats a document number without database access.
func FormatDocumentNumber(prefix string, date time.Time, serial, serialDigits int) string {
	periodKey := date.In(WIB()).Format("20060102")
	return fmt.Sprintf("%s%s%0*d", prefix, periodKey, serialDigits, serial)
}

// NextMasterCode generates a concurrency-safe master code (<PREFIX><YYYY><4-digit serial>)
// using SELECT ... FOR UPDATE inside an active transaction.
func NextMasterCode(ctx context.Context, tx pgx.Tx, prefix string, year int) (string, error) {
	periodKey := fmt.Sprintf("%04d", year)
	serial, err := nextSequenceValue(ctx, tx, prefix, periodKey)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%s%04d", prefix, periodKey, serial), nil
}

func nextSequenceValue(ctx context.Context, tx pgx.Tx, prefix, periodKey string) (int, error) {
	_, err := tx.Exec(ctx, `
		INSERT INTO cdt.document_sequences (prefix, period_key, last_serial)
		VALUES ($1, $2, 0)
		ON CONFLICT (prefix, period_key) DO NOTHING
	`, prefix, periodKey)
	if err != nil {
		return 0, fmt.Errorf("ensure sequence row (%s/%s): %w", prefix, periodKey, err)
	}

	var lastSerial int
	err = tx.QueryRow(ctx, `
		SELECT last_serial
		FROM cdt.document_sequences
		WHERE prefix = $1 AND period_key = $2
		FOR UPDATE
	`, prefix, periodKey).Scan(&lastSerial)
	if err != nil {
		return 0, fmt.Errorf("lock sequence row (%s/%s): %w", prefix, periodKey, err)
	}

	next := lastSerial + 1
	_, err = tx.Exec(ctx, `
		UPDATE cdt.document_sequences
		SET last_serial = $1, updated_at = NOW()
		WHERE prefix = $2 AND period_key = $3
	`, next, prefix, periodKey)
	if err != nil {
		return 0, fmt.Errorf("update sequence row (%s/%s): %w", prefix, periodKey, err)
	}
	return next, nil
}

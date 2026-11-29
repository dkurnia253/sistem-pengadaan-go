package repository

import (
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"sistem-pengadaan-go/internal/domain"
)

func lookupPattern(query string) string {
	escaped := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(query)
	return "%" + escaped + "%"
}

func scanLookupOptions(rows pgx.Rows) ([]domain.LookupOption, error) {
	var options []domain.LookupOption
	for rows.Next() {
		var option domain.LookupOption
		if err := rows.Scan(&option.ID, &option.Label); err != nil {
			return nil, fmt.Errorf("scan lookup option: %w", err)
		}
		options = append(options, option)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate lookup options: %w", err)
	}
	return options, nil
}

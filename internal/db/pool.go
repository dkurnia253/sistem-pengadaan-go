package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var wibLocation = loadWIB()

func loadWIB() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

// WIB returns the Asia/Jakarta location.
func WIB() *time.Location {
	return wibLocation
}

// NowWIB returns the current time in Asia/Jakarta.
func NowWIB() time.Time {
	return time.Now().In(wibLocation)
}

// NewPool creates a pgxpool configured for Supabase PostgreSQL (schema cdt, Asia/Jakarta).
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	// Compatible with both Session and Transaction poolers.
	poolCfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec
	if poolCfg.ConnConfig.RuntimeParams == nil {
		poolCfg.ConnConfig.RuntimeParams = map[string]string{}
	}
	poolCfg.ConnConfig.RuntimeParams["TimeZone"] = "Asia/Jakarta"
	poolCfg.ConnConfig.RuntimeParams["search_path"] = "cdt,public"

	poolCfg.MaxConns = 10
	poolCfg.MinConns = 1
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create db pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

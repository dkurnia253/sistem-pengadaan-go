package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config holds application runtime settings without exposing secret values in logs.
type Config struct {
	AppEnv               string
	AppPort              string
	DatabaseURL          string
	MigrationDatabaseURL string
	SeedSuperadminUser   string
	seedSuperadminPass   string // unexported: never log
}

// SeedSuperadminPass returns the seed password only for use by the bootstrap function.
// It is unexported to prevent accidental logging elsewhere.
func (c *Config) SeedSuperadminPass() string { return c.seedSuperadminPass }

// HasSeedCredentials returns true only when both SEED_SUPERADMIN_USER and SEED_SUPERADMIN_PASS are set.
func (c *Config) HasSeedCredentials() bool {
	return c.SeedSuperadminUser != "" && c.seedSuperadminPass != ""
}

// Load reads environment variables (loading .env if present) and validates required settings.
func Load(requireMigrationURL bool) (*Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return nil, err
	}

	cfg := &Config{
		AppEnv:               getEnvOrDefault("APP_ENV", "development"),
		AppPort:              getEnvOrDefault("APP_PORT", "8080"),
		DatabaseURL:          strings.TrimSpace(os.Getenv("DATABASE_URL")),
		MigrationDatabaseURL: strings.TrimSpace(os.Getenv("MIGRATION_DATABASE_URL")),
		SeedSuperadminUser:   strings.TrimSpace(os.Getenv("SEED_SUPERADMIN_USER")),
		seedSuperadminPass:   strings.TrimSpace(os.Getenv("SEED_SUPERADMIN_PASS")),
	}

	if requireMigrationURL {
		if cfg.MigrationDatabaseURL == "" {
			cfg.MigrationDatabaseURL = cfg.DatabaseURL
		}
		if cfg.MigrationDatabaseURL == "" {
			return nil, fmt.Errorf("MIGRATION_DATABASE_URL or DATABASE_URL is required")
		}
		return cfg, nil
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

// IsProduction returns true when APP_ENV is set to production.
func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.AppEnv, "production")
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return nil
}

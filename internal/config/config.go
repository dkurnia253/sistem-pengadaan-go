package config

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds application runtime settings without exposing secret values in logs.
type Config struct {
	AppEnv               string
	AppPort              string
	AppPublicOrigin      string
	SessionCookieSecure  bool
	LoginRateLimitMax    int
	LoginRateLimitWindow time.Duration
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
		AppPublicOrigin:      strings.TrimSpace(os.Getenv("APP_PUBLIC_ORIGIN")),
		DatabaseURL:          strings.TrimSpace(os.Getenv("DATABASE_URL")),
		MigrationDatabaseURL: strings.TrimSpace(os.Getenv("MIGRATION_DATABASE_URL")),
		SeedSuperadminUser:   strings.TrimSpace(os.Getenv("SEED_SUPERADMIN_USER")),
		seedSuperadminPass:   strings.TrimSpace(os.Getenv("SEED_SUPERADMIN_PASS")),
	}

	var err error
	cfg.AppPublicOrigin, err = normalizeOrigin(cfg.AppPublicOrigin)
	if err != nil {
		return nil, fmt.Errorf("APP_PUBLIC_ORIGIN must be an http(s) origin without a path")
	}
	if !requireMigrationURL && cfg.IsProduction() && cfg.AppPublicOrigin == "" {
		return nil, fmt.Errorf("APP_PUBLIC_ORIGIN is required in production")
	}

	cfg.SessionCookieSecure, err = parseBoolEnv("SESSION_COOKIE_SECURE", cfg.IsProduction())
	if err != nil {
		return nil, err
	}
	if cfg.IsProduction() && !cfg.SessionCookieSecure {
		return nil, fmt.Errorf("SESSION_COOKIE_SECURE must be true in production")
	}

	cfg.LoginRateLimitMax, err = parseIntEnv("LOGIN_RATE_LIMIT_MAX_ATTEMPTS", 5)
	if err != nil || cfg.LoginRateLimitMax < 1 {
		return nil, fmt.Errorf("LOGIN_RATE_LIMIT_MAX_ATTEMPTS must be a positive integer")
	}
	cfg.LoginRateLimitWindow, err = parseDurationEnv("LOGIN_RATE_LIMIT_WINDOW", 15*time.Minute)
	if err != nil || cfg.LoginRateLimitWindow <= 0 {
		return nil, fmt.Errorf("LOGIN_RATE_LIMIT_WINDOW must be a positive duration")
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

func normalizeOrigin(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		(parsed.Path != "" && parsed.Path != "/") ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("invalid origin")
	}
	return strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host), nil
}

func parseBoolEnv(key string, fallback bool) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return value, nil
}

func parseIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	return value, nil
}

func parseDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a positive duration", key)
	}
	return value, nil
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

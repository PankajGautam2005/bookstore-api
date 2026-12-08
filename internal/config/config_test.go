package config_test

import (
	"strings"
	"testing"

	"bookstore-api/internal/config"
)

const (
	goodDSN    = "postgres://u:p@localhost:5434/db?sslmode=disable"
	goodSecret = "0123456789abcdef0123456789abcdef"
)

// setEnv sets all four variables; t.Setenv restores them after the test.
func setEnv(t *testing.T, port, dsn, secret, level string) {
	t.Helper()
	t.Setenv("PORT", port)
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("JWT_SECRET", secret)
	t.Setenv("LOG_LEVEL", level)
}

func TestLoadDefaults(t *testing.T) {
	setEnv(t, "", goodDSN, goodSecret, "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.LogLevel != "info" {
		t.Errorf("defaults: port=%q level=%q", cfg.Port, cfg.LogLevel)
	}
}

func TestLoadFromEnv(t *testing.T) {
	setEnv(t, "9000", goodDSN, goodSecret, "DEBUG")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "9000" || cfg.DatabaseURL != goodDSN || cfg.JWTSecret != goodSecret || cfg.LogLevel != "debug" {
		t.Errorf("got %+v", cfg)
	}
}

func TestLoadValidation(t *testing.T) {
	tests := []struct {
		name                     string
		port, dsn, secret, level string
		wantErr                  string
	}{
		{"missing database url", "", "", goodSecret, "", "DATABASE_URL is required"},
		{"missing jwt secret", "", goodDSN, "", "", "JWT_SECRET is required"},
		{"short jwt secret", "", goodDSN, "short", "", "too weak"},
		{"placeholder jwt secret", "", goodDSN, "Please-CHANGEME-before-deploying-0123", "", "placeholder"},
		{"repeated-char jwt secret", "", goodDSN, strings.Repeat("a", 40), "", "repeats one character"},
		{"bad port text", "abc", goodDSN, goodSecret, "", "PORT must be"},
		{"port out of range", "70000", goodDSN, goodSecret, "", "PORT must be"},
		{"bad log level", "", goodDSN, goodSecret, "verbose", "LOG_LEVEL must be"},
		{"wrong db scheme", "", "mysql://u:p@h/db", goodSecret, "", "DATABASE_URL must be"},
		{"db url without host", "", "postgres://", goodSecret, "", "DATABASE_URL must be"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, tc.port, tc.dsn, tc.secret, tc.level)
			cfg, err := config.Load()
			if err == nil {
				t.Fatalf("expected error, got %+v", cfg)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q does not contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestLoadReportsAllProblemsAtOnce(t *testing.T) {
	setEnv(t, "nope", "", "", "loud")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"PORT", "DATABASE_URL", "JWT_SECRET", "LOG_LEVEL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %s: %v", want, err)
		}
	}
}

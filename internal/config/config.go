// Package config loads and validates application settings from the environment.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const (
	defaultPort     = "8080"
	defaultLogLevel = "info"

	minJWTSecretLen = 32
)

// Config holds every setting the application needs.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	LogLevel    string
}

var validLogLevels = map[string]bool{"debug": true, "info": true, "warn": true, "error": true}

// Words that mark a secret as a placeholder rather than a random value.
var weakMarkers = []string{"changeme", "change-me", "change_me", "password", "your-secret", "your_secret", "jwt_secret", "secret123"}

func isWeakSecret(s string) bool {
	lower := strings.ToLower(s)
	for _, m := range weakMarkers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	// A single repeated character, e.g. "aaaa...".
	return strings.Trim(lower, lower[:1]) == ""
}

// Load reads configuration from environment variables, applies defaults and
// validates the result. It reports all problems at once so they can be fixed
// in a single pass.
func Load() (*Config, error) {
	cfg := &Config{
		Port:        getEnv("PORT", defaultPort),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		LogLevel:    strings.ToLower(getEnv("LOG_LEVEL", defaultLogLevel)),
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}
	return cfg, nil
}

func (c *Config) validate() error {
	var errs []error

	if p, err := strconv.Atoi(c.Port); err != nil || p < 1 || p > 65535 {
		errs = append(errs, fmt.Errorf("PORT must be a number between 1 and 65535, got %q", c.Port))
	}

	switch {
	case c.DatabaseURL == "":
		errs = append(errs, errors.New("DATABASE_URL is required"))
	default:
		u, err := url.Parse(c.DatabaseURL)
		if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
			errs = append(errs, errors.New("DATABASE_URL must be a URL like postgres://user:pass@host:5432/dbname"))
		}
	}

	switch {
	case c.JWTSecret == "":
		errs = append(errs, errors.New("JWT_SECRET is required (generate one with: openssl rand -hex 32)"))
	case len(c.JWTSecret) < minJWTSecretLen:
		errs = append(errs, fmt.Errorf("JWT_SECRET is too weak: need at least %d characters, got %d", minJWTSecretLen, len(c.JWTSecret)))
	case isWeakSecret(c.JWTSecret):
		errs = append(errs, errors.New("JWT_SECRET is too weak: it looks like a placeholder or repeats one character; use a random value"))
	}

	if !validLogLevels[c.LogLevel] {
		errs = append(errs, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error; got %q", c.LogLevel))
	}

	return errors.Join(errs...)
}

// getEnv returns the variable's value, or fallback when it is unset or blank.
func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

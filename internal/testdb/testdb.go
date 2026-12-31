// Package testdb gates PostgreSQL and PostGIS integration tests through
// environment variables and clear skip behaviour.
package testdb

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
)

const (
	// DatabaseURLEnv names the PostgreSQL integration database URL.
	DatabaseURLEnv = "BERING_TEST_DATABASE_URL"
	// PostGISURLEnv names the PostGIS integration database URL.
	PostGISURLEnv = "BERING_TEST_POSTGIS_URL"
)

// ErrNotConfigured reports that an integration database URL is not set.
var ErrNotConfigured = errors.New("integration database URL is not configured")

// TestingT is the testing surface used for skip and failure reporting.
type TestingT interface {
	Helper()
	Skipf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// Lookup reads and validates a PostgreSQL URL from the named environment
// variable. Missing or blank values return ErrNotConfigured.
func Lookup(envVar string) (string, error) {
	raw := strings.TrimSpace(os.Getenv(envVar))
	if raw == "" {
		return "", fmt.Errorf("%w: %s", ErrNotConfigured, envVar)
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid %s: expected a postgres:// or postgresql:// URL", envVar)
	}
	switch strings.ToLower(parsed.Scheme) {
	case "postgres", "postgresql":
		return raw, nil
	default:
		return "", fmt.Errorf("invalid %s: expected a postgres:// or postgresql:// URL", envVar)
	}
}

// Require returns the integration URL from envVar or skips the calling test
// when it is not configured. Invalid configured URLs fail the test.
func Require(t TestingT, envVar string) string {
	t.Helper()
	raw, err := Lookup(envVar)
	if errors.Is(err, ErrNotConfigured) {
		t.Skipf("%s is not set; skipping integration test", envVar)
		return ""
	}
	if err != nil {
		t.Fatalf("%v", err)
		return ""
	}
	return raw
}

// RequireDatabase returns BERING_TEST_DATABASE_URL or skips the test.
func RequireDatabase(t TestingT) string {
	t.Helper()
	return Require(t, DatabaseURLEnv)
}

// RequirePostGIS returns BERING_TEST_POSTGIS_URL or skips the test.
func RequirePostGIS(t TestingT) string {
	t.Helper()
	return Require(t, PostGISURLEnv)
}

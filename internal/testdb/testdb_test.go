package testdb

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

type fakeTestingT struct {
	helperCalls  int
	skipCalls    int
	fatalCalls   int
	skipMessage  string
	fatalMessage string
}

func (f *fakeTestingT) Helper() {
	f.helperCalls++
}

func (f *fakeTestingT) Skipf(format string, args ...any) {
	f.skipCalls++
	f.skipMessage = fmt.Sprintf(format, args...)
}

func (f *fakeTestingT) Fatalf(format string, args ...any) {
	f.fatalCalls++
	f.fatalMessage = fmt.Sprintf(format, args...)
}

func TestLookup(t *testing.T) {
	const envVar = "BERING_TEST_HARNESS_URL"
	valid := []string{
		"postgres://user:pass@localhost:5432/app",
		"postgresql://localhost/app",
		"POSTGRES://localhost/app",
	}
	for _, raw := range valid {
		t.Run("valid "+raw, func(t *testing.T) {
			t.Setenv(envVar, "  "+raw+"  ")
			got, err := Lookup(envVar)
			if err != nil || got != raw {
				t.Fatalf("Lookup() = %q, %v; want %q", got, err, raw)
			}
		})
	}
	for _, raw := range []string{"", "   "} {
		t.Run("unset", func(t *testing.T) {
			t.Setenv(envVar, raw)
			if _, err := Lookup(envVar); !errors.Is(err, ErrNotConfigured) {
				t.Fatalf("Lookup() error = %v, want ErrNotConfigured", err)
			}
		})
	}
	invalid := []string{
		"mysql://user:secret@localhost/app",
		"postgres://user:secret@localhost/%zz",
		"localhost/app",
	}
	for _, raw := range invalid {
		t.Run("invalid "+raw, func(t *testing.T) {
			t.Setenv(envVar, raw)
			if _, err := Lookup(envVar); err == nil ||
				!strings.Contains(err.Error(), "expected a postgres:// or postgresql:// URL") {
				t.Fatalf("Lookup() error = %v, want URL validation error", err)
			} else if strings.Contains(err.Error(), "secret") {
				t.Fatalf("Lookup() error leaked secret: %v", err)
			}
		})
	}
}

func TestRequireGating(t *testing.T) {
	const envVar = "BERING_TEST_HARNESS_URL"
	t.Run("skip when unset", func(t *testing.T) {
		t.Setenv(envVar, "")
		fake := &fakeTestingT{}
		if got := Require(fake, envVar); got != "" {
			t.Fatalf("Require() = %q, want empty", got)
		}
		if fake.helperCalls != 1 || fake.skipCalls != 1 || fake.fatalCalls != 0 {
			t.Fatalf("calls = %#v", fake)
		}
		if !strings.Contains(fake.skipMessage, envVar) || !strings.Contains(fake.skipMessage, "skipping") {
			t.Fatalf("skip message = %q", fake.skipMessage)
		}
	})
	t.Run("fail when invalid", func(t *testing.T) {
		t.Setenv(envVar, "mysql://user:secret@localhost/app")
		fake := &fakeTestingT{}
		if got := Require(fake, envVar); got != "" {
			t.Fatalf("Require() = %q, want empty", got)
		}
		if fake.helperCalls != 1 || fake.skipCalls != 0 || fake.fatalCalls != 1 {
			t.Fatalf("calls = %#v", fake)
		}
		if strings.Contains(fake.fatalMessage, "secret") {
			t.Fatalf("fatal message leaked secret: %q", fake.fatalMessage)
		}
	})
	t.Run("return configured URL", func(t *testing.T) {
		const raw = "postgres://user:pass@localhost:5432/app"
		t.Setenv(envVar, raw)
		fake := &fakeTestingT{}
		if got := Require(fake, envVar); got != raw {
			t.Fatalf("Require() = %q, want %q", got, raw)
		}
		if fake.helperCalls != 1 || fake.skipCalls != 0 || fake.fatalCalls != 0 {
			t.Fatalf("calls = %#v", fake)
		}
	})
}

func TestRequireDatabaseAndPostGIS(t *testing.T) {
	databaseURL := "postgres://localhost/database"
	postgisURL := "postgresql://localhost/postgis"
	t.Setenv(DatabaseURLEnv, databaseURL)
	t.Setenv(PostGISURLEnv, postgisURL)
	databaseFake := &fakeTestingT{}
	if got := RequireDatabase(databaseFake); got != databaseURL {
		t.Fatalf("RequireDatabase() = %q, want %q", got, databaseURL)
	}
	if databaseFake.helperCalls != 2 {
		t.Fatalf("RequireDatabase() helper calls = %d, want 2", databaseFake.helperCalls)
	}
	postGISFake := &fakeTestingT{}
	if got := RequirePostGIS(postGISFake); got != postgisURL {
		t.Fatalf("RequirePostGIS() = %q, want %q", got, postgisURL)
	}
	if postGISFake.helperCalls != 2 {
		t.Fatalf("RequirePostGIS() helper calls = %d, want 2", postGISFake.helperCalls)
	}
}

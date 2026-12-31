package postgres

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readTypeFixture(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "types", name))
	if err != nil {
		t.Fatalf("read type fixture %s: %v", name, err)
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.Split(strings.TrimSpace(text), "\n")
}

func TestCanonicalPostgresTypeGolden(t *testing.T) {
	lines := readTypeFixture(t, "format-type.tsv")
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "# format_type\tcanonical") {
		t.Fatalf("unexpected type fixture header: %#v", lines)
	}
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			t.Fatalf("malformed type fixture line %q", line)
		}
		canonical, err := canonicalPostgresType(parts[0])
		if err != nil {
			t.Fatalf("canonicalPostgresType(%q) error = %v", parts[0], err)
		}
		if canonical != parts[1] {
			t.Fatalf("canonicalPostgresType(%q) = %q, want %q", parts[0], canonical, parts[1])
		}
		typeRef, err := parsePostgresType(parts[0])
		if err != nil {
			t.Fatalf("parsePostgresType(%q) error = %v", parts[0], err)
		}
		if typeRef.String() != parts[1] {
			t.Fatalf("parsePostgresType(%q).String() = %q, want %q", parts[0], typeRef.String(), parts[1])
		}
	}
}

func TestParsePostgresTypeInvalid(t *testing.T) {
	for _, line := range readTypeFixture(t, "invalid.txt") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, err := parsePostgresType(line); err == nil ||
			!strings.Contains(err.Error(), "invalid PostgreSQL type") {
			t.Fatalf("parsePostgresType(%q) error = %v, want invalid type error", line, err)
		}
		if _, err := canonicalPostgresType(line); err == nil {
			t.Fatalf("canonicalPostgresType(%q) error = nil, want error", line)
		}
	}
}

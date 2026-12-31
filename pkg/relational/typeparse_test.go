package relational

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseTypeValidFixtures(t *testing.T) {
	for _, fixturePath := range []string{
		filepath.Join("testdata", "types", "valid.txt"),
		filepath.Join("testdata", "types", "valid_crlf.txt"),
	} {
		t.Run(filepath.Base(fixturePath), func(t *testing.T) {
			file, err := os.Open(fixturePath)
			if err != nil {
				t.Fatalf("open fixture: %v", err)
			}
			defer file.Close()
			scanner := bufio.NewScanner(file)
			lineNumber := 0
			for scanner.Scan() {
				lineNumber++
				line := scanner.Text()
				if strings.HasPrefix(line, "#") {
					continue
				}
				parts := strings.Split(line, "\t")
				if len(parts) != 2 {
					t.Fatalf("line %d: expected 2 tab-separated fields: %q", lineNumber, line)
				}
				parsed, err := ParseType(parts[0])
				if err != nil {
					t.Fatalf("line %d ParseType(%q) error = %v", lineNumber, parts[0], err)
				}
				if got := parsed.String(); got != parts[1] {
					t.Fatalf("line %d ParseType(%q).String() = %q, want %q", lineNumber, parts[0], got, parts[1])
				}
				reparsed, err := ParseType(parsed.String())
				if err != nil {
					t.Fatalf("line %d reparse error = %v", lineNumber, err)
				}
				if reparsed.String() != parsed.String() || !equalTypeRef(reparsed, parsed) {
					t.Fatalf("line %d round-trip mismatch: %#v vs %#v", lineNumber, reparsed, parsed)
				}
			}
			if err := scanner.Err(); err != nil {
				t.Fatalf("scan fixture: %v", err)
			}
		})
	}
}

func equalTypeRef(left, right TypeRef) bool {
	if left.Name != right.Name || left.Schema != right.Schema ||
		left.ArrayDimensions != right.ArrayDimensions || len(left.Modifiers) != len(right.Modifiers) {
		return false
	}
	for i := range left.Modifiers {
		if left.Modifiers[i] != right.Modifiers[i] {
			return false
		}
	}
	return true
}

func TestParseTypeInvalidFixtures(t *testing.T) {
	for _, fixturePath := range []string{
		filepath.Join("testdata", "types", "invalid.txt"),
		filepath.Join("testdata", "types", "invalid_crlf.txt"),
	} {
		t.Run(filepath.Base(fixturePath), func(t *testing.T) {
			file, err := os.Open(fixturePath)
			if err != nil {
				t.Fatalf("open fixture: %v", err)
			}
			defer file.Close()
			scanner := bufio.NewScanner(file)
			lineNumber := 0
			for scanner.Scan() {
				lineNumber++
				input := scanner.Text()
				if strings.HasPrefix(input, "#") {
					continue
				}
				if _, err := ParseType(input); !errors.Is(err, ErrInvalidType) {
					t.Fatalf("line %d ParseType(%q) error = %v, want ErrInvalidType", lineNumber, input, err)
				}
			}
			if err := scanner.Err(); err != nil {
				t.Fatalf("scan fixture: %v", err)
			}
		})
	}
}

func TestParseTypeCanonicalFields(t *testing.T) {
	parsed, err := ParseType("MySchema.Varchar( 255 )[]")
	if err != nil {
		t.Fatalf("ParseType() error = %v", err)
	}
	want := TypeRef{Name: "varchar", Schema: "myschema", Modifiers: []string{"255"}, ArrayDimensions: 1}
	if !equalTypeRef(parsed, want) {
		t.Fatalf("ParseType() = %#v, want %#v", parsed, want)
	}
	quoted, err := ParseType(`"MySchema"."MyType"(A, "B")`)
	if err != nil {
		t.Fatalf("ParseType() quoted error = %v", err)
	}
	if quoted.Schema != `"MySchema"` || quoted.Name != `"MyType"` || len(quoted.Modifiers) != 2 {
		t.Fatalf("ParseType() quoted = %#v", quoted)
	}
}

func TestParseTypeEdgeCoverage(t *testing.T) {
	cases := []string{
		"a",
		"a.b",
		"type(1)",
		"type((1, 2), 3)",
		"type(1.2)",
		"\"a\"",
		"\"a\"\"b\"",
		"a (1)",
		"a(1) b",
		"\"a\"(1)",
		"a.b(1)",
		"\"a.b\".c",
	}
	for _, input := range cases {
		if _, err := ParseType(input); err != nil {
			t.Fatalf("ParseType(%q) error = %v", input, err)
		}
	}
	// Ensure unusual but valid quoted identifiers and nested modifier tokens render.
	parsed, err := ParseType(`"mySchema"."my""Type"("A, B", (1, 2))`)
	if err != nil {
		t.Fatalf("ParseType() quoted nested error = %v", err)
	}
	if parsed.String() != `"mySchema"."my""Type"("A, B", (1, 2))` {
		t.Fatalf("String() = %q", parsed.String())
	}
}

func TestParseTypeAdditionalErrors(t *testing.T) {
	cases := []string{
		"a. b.c",
		"type(\"unterminated)",
		"type(1,,2)",
		"type(,1)",
		"type(1,)",
		"\"a\"b.c",
		"\"\".c",
		"a.\"\"",
		"a.\"x\"y",
		"a.1x",
		"a.x-y",
	}
	for _, input := range cases {
		if _, err := ParseType(input); !errors.Is(err, ErrInvalidType) {
			t.Fatalf("ParseType(%q) error = %v, want ErrInvalidType", input, err)
		}
	}
}

func TestTypeParserHelperErrors(t *testing.T) {
	if _, err := parseSimpleIdentifier(""); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("parseSimpleIdentifier empty error = %v", err)
	}
	if _, err := parseSimpleIdentifier(`"a`); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("parseSimpleIdentifier unterminated error = %v", err)
	}
	if _, err := parseSimpleIdentifier(`"a"b`); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("parseSimpleIdentifier trailing error = %v", err)
	}
	if _, _, err := parseTypeNameAndModifiers("type(1"); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("parseTypeNameAndModifiers unbalanced error = %v", err)
	}
	if _, err := normalizeTypeWords(`"a`); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("normalizeTypeWords unterminated error = %v", err)
	}
	if _, err := normalizeTypeWords(""); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("normalizeTypeWords empty error = %v", err)
	}
	for _, input := range []string{"1)", `"a`, "(1"} {
		if _, err := splitModifiers(input); !errors.Is(err, ErrInvalidType) {
			t.Fatalf("splitModifiers(%q) error = %v, want ErrInvalidType", input, err)
		}
	}
	if _, err := ParseType("type(a\x01b)"); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("ParseType control character error = %v, want ErrInvalidType", err)
	}
}

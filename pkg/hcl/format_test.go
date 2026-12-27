package hcl

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func toLF(source []byte) []byte {
	return bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n"))
}

func TestFormatGoldenAndIdempotent(t *testing.T) {
	input, err := os.ReadFile("testdata/format/unformatted.input.hcl")
	if err != nil {
		t.Fatalf("read input: %v", err)
	}
	input = toLF(input)
	expected, err := os.ReadFile("testdata/format/unformatted.expected.hcl")
	if err != nil {
		t.Fatalf("read expected: %v", err)
	}
	expected = toLF(expected)
	formatted, diagnostics := Format(input, "testdata/format/unformatted.input.hcl")
	if len(diagnostics) != 0 {
		t.Fatalf("Format() diagnostics = %#v", diagnostics)
	}
	if !bytes.Equal(formatted, expected) {
		t.Fatalf("Format() =\n%s\nwant\n%s", formatted, expected)
	}
	for _, comment := range []string{"# header comment", "# inline comment", "// trailing comment", "// comment before"} {
		if !strings.Contains(string(formatted), comment) {
			t.Fatalf("formatted output lost comment %q", comment)
		}
	}
	again, diagnostics := Format(formatted, "formatted.hcl")
	if len(diagnostics) != 0 {
		t.Fatalf("Format(formatted) diagnostics = %#v", diagnostics)
	}
	if !bytes.Equal(again, formatted) {
		t.Fatalf("Format() is not idempotent:\n%s\nvs\n%s", again, formatted)
	}
}

func TestFormatLineEndings(t *testing.T) {
	input, err := os.ReadFile("testdata/format/unformatted.input.hcl")
	if err != nil {
		t.Fatalf("read input: %v", err)
	}
	input = toLF(input)
	expected, err := os.ReadFile("testdata/format/unformatted.expected.hcl")
	if err != nil {
		t.Fatalf("read expected: %v", err)
	}
	expected = toLF(expected)
	for _, testCase := range []struct {
		name string
		line []byte
	}{
		{name: "CRLF", line: []byte("\r\n")},
		{name: "CR", line: []byte("\r")},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			converted := bytes.ReplaceAll(input, []byte("\n"), testCase.line)
			formatted, diagnostics := Format(converted, "line-endings.hcl")
			if len(diagnostics) != 0 {
				t.Fatalf("Format() diagnostics = %#v", diagnostics)
			}
			if !bytes.Equal(formatted, expected) {
				t.Fatalf("Format(%s) =\n%s\nwant\n%s", testCase.name, formatted, expected)
			}
		})
	}
}

func TestFormatInvalidAndEmpty(t *testing.T) {
	invalid, err := os.ReadFile("testdata/format/invalid.hcl")
	if err != nil {
		t.Fatalf("read invalid fixture: %v", err)
	}
	formatted, diagnostics := Format(invalid, "testdata/format/invalid.hcl")
	if formatted != nil {
		t.Fatalf("Format(invalid) output = %q, want nil", formatted)
	}
	if len(diagnostics) == 0 {
		t.Fatal("Format(invalid) returned no diagnostics")
	}
	empty, diagnostics := Format(nil, "empty.hcl")
	if len(empty) != 0 || len(diagnostics) != 0 {
		t.Fatalf("Format(empty) = %q, %#v", empty, diagnostics)
	}
}

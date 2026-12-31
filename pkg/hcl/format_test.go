package hcl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/schema"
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

func readLineEndingFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "line-endings", name))
	if err != nil {
		t.Fatalf("read line ending fixture %s: %v", name, err)
	}
	return data
}

func TestLineEndingFixtureFormatting(t *testing.T) {
	lfFixture := readLineEndingFixture(t, "valid.lf.hcl")
	crlfFixture := readLineEndingFixture(t, "valid.crlf.hcl")
	windowsPathFixture := readLineEndingFixture(t, filepath.Join("windows path", "schema.pg.hcl"))
	expected := toLF(readLineEndingFixture(t, "valid.expected.hcl"))
	lfBase := toLF(lfFixture)
	if !bytes.Equal(toLF(crlfFixture), lfBase) {
		t.Fatal("LF and CRLF fixtures have different content")
	}
	cases := []struct {
		name   string
		source []byte
	}{
		{name: "fixture LF", source: lfFixture},
		{name: "fixture CRLF", source: crlfFixture},
		{name: "derived LF", source: lfBase},
		{name: "derived CRLF", source: bytes.ReplaceAll(lfBase, []byte("\n"), []byte("\r\n"))},
		{name: "derived CR", source: bytes.ReplaceAll(lfBase, []byte("\n"), []byte("\r"))},
		{
			name:   "windows path fixture",
			source: windowsPathFixture,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			formatted, diagnostics := Format(
				testCase.source,
				filepath.Join("testdata", "line-endings", "windows path", "schema.hcl"),
			)
			if len(diagnostics) != 0 {
				t.Fatalf("Format() diagnostics = %#v", diagnostics)
			}
			if !bytes.Equal(formatted, expected) {
				t.Fatalf("Format() =\n%s\nwant\n%s", formatted, expected)
			}
		})
	}
}

func TestInvalidLineEndingFixtureDiagnostics(t *testing.T) {
	lfFixture := readLineEndingFixture(t, "invalid.lf.hcl")
	crlfFixture := readLineEndingFixture(t, "invalid.crlf.hcl")
	lfBase := toLF(lfFixture)
	if !bytes.Equal(toLF(crlfFixture), lfBase) {
		t.Fatal("LF and CRLF invalid fixtures have different content")
	}
	sources := [][]byte{
		lfFixture,
		crlfFixture,
		lfBase,
		bytes.ReplaceAll(lfBase, []byte("\n"), []byte("\r\n")),
		bytes.ReplaceAll(lfBase, []byte("\n"), []byte("\r")),
	}
	var baseline []schema.Diagnostic
	for index, source := range sources {
		formatted, diagnostics := Format(source, "invalid.hcl")
		if formatted != nil {
			t.Fatalf("Format(source %d) output = %q, want nil", index, formatted)
		}
		if len(diagnostics) == 0 {
			t.Fatalf("Format(source %d) returned no diagnostics", index)
		}
		if index == 0 {
			baseline = diagnostics
			continue
		}
		if len(diagnostics) != len(baseline) {
			t.Fatalf("Format(source %d) diagnostics = %#v, want %#v", index, diagnostics, baseline)
		}
		for diagnosticIndex := range baseline {
			if diagnostics[diagnosticIndex] != baseline[diagnosticIndex] {
				t.Fatalf("Format(source %d) diagnostic %d = %#v, want %#v",
					index, diagnosticIndex, diagnostics[diagnosticIndex], baseline[diagnosticIndex])
			}
		}
	}
}

func TestWindowsPathLineEndingDiagnostics(t *testing.T) {
	lf := toLF(readLineEndingFixture(t, "invalid.lf.hcl"))
	windowsPath := `C:\schemas\line endings\broken.hcl`
	for _, source := range [][]byte{
		lf,
		bytes.ReplaceAll(lf, []byte("\n"), []byte("\r\n")),
	} {
		formatted, diagnostics := Format(source, windowsPath)
		if formatted != nil || len(diagnostics) == 0 || diagnostics[0].File != windowsPath {
			t.Fatalf("Format(%q) = %q, %#v", windowsPath, formatted, diagnostics)
		}
		_, parseDiagnostics := ParseFile(windowsPath, source)
		if len(parseDiagnostics) == 0 || parseDiagnostics[0].File != windowsPath {
			t.Fatalf("ParseFile(%q) diagnostics = %#v", windowsPath, parseDiagnostics)
		}
	}
	validPath := filepath.Join("testdata", "line-endings", "windows path", "schema.pg.hcl")
	source, err := os.ReadFile(validPath)
	if err != nil {
		t.Fatalf("read windows path fixture: %v", err)
	}
	formatted, diagnostics := Format(source, validPath)
	if len(diagnostics) != 0 ||
		!bytes.Equal(formatted, toLF(readLineEndingFixture(t, "valid.expected.hcl"))) {
		t.Fatalf("Format(%q) = %q, %#v", validPath, formatted, diagnostics)
	}
}

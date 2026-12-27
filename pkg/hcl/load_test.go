package hcl

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDirectoryValid(t *testing.T) {
	result, err := LoadDirectory("testdata/load/valid")
	if err != nil {
		t.Fatalf("LoadDirectory() error = %v", err)
	}
	if len(result.Diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v, want none", result.Diagnostics)
	}
	wantFiles := []string{
		filepath.Join("testdata", "load", "valid", "a.hcl"),
		filepath.Join("testdata", "load", "valid", "b.pg.hcl"),
	}
	if len(result.Directory.Files) != len(wantFiles) {
		t.Fatalf("Directory.Files = %#v, want %#v", result.Directory.Files, wantFiles)
	}
	for i, want := range wantFiles {
		if result.Directory.Files[i] != want || result.Files[i].Path != want {
			t.Fatalf("file %d = %q / %q, want %q", i, result.Directory.Files[i], result.Files[i].Path, want)
		}
		if len(result.Files[i].Source) == 0 || len(result.Files[i].Body.Blocks) != 1 {
			t.Fatalf("parsed file %d = %#v", i, result.Files[i])
		}
	}
}

func TestLoadDirectoryInvalidCollectsSortedDiagnostics(t *testing.T) {
	result, err := LoadDirectory("testdata/load/invalid")
	if err != nil {
		t.Fatalf("LoadDirectory() error = %v", err)
	}
	if len(result.Diagnostics) < 2 {
		t.Fatalf("diagnostics = %#v, want at least two", result.Diagnostics)
	}
	previous := ""
	for _, diagnostic := range result.Diagnostics {
		if diagnostic.Severity == "" || diagnostic.Message == "" || diagnostic.Range.Start.Line == 0 {
			t.Fatalf("incomplete diagnostic: %#v", diagnostic)
		}
		if previous != "" && diagnostic.File < previous {
			t.Fatalf("diagnostics are not sorted by file: %q after %q", diagnostic.File, previous)
		}
		previous = diagnostic.File
	}
	if !strings.HasSuffix(result.Diagnostics[0].File, "broken_a.hcl") {
		t.Fatalf("first diagnostic file = %q, want broken_a.hcl", result.Diagnostics[0].File)
	}
}

func TestLoadDirectoryEmpty(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("ignored"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := LoadDirectory(dir)
	if err != nil {
		t.Fatalf("LoadDirectory() error = %v", err)
	}
	if len(result.Directory.Files) != 0 || len(result.Files) != 0 || len(result.Diagnostics) != 0 {
		t.Fatalf("empty directory result = %#v", result)
	}
}

func TestLoadDirectoryErrors(t *testing.T) {
	if _, err := LoadDirectory(filepath.Join("testdata", "missing")); err == nil ||
		!strings.Contains(err.Error(), "read schema directory") {
		t.Fatalf("missing directory error = %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "schema.hcl"), []byte(`schema "public" {}`), 0o644); err != nil {
		t.Fatal(err)
	}
	original := readFile
	readFile = func(string) ([]byte, error) { return nil, errors.New("boom") }
	t.Cleanup(func() { readFile = original })
	if _, err := LoadDirectory(dir); err == nil ||
		!strings.Contains(err.Error(), "read schema file") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("read error = %v", err)
	}
}

func TestParseFileDirect(t *testing.T) {
	source := []byte("schema \"public\" {}\n")
	parsed, diagnostics := ParseFile("direct.hcl", source)
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	if parsed.Path != "direct.hcl" || string(parsed.Source) != string(source) || len(parsed.Body.Blocks) != 1 {
		t.Fatalf("ParseFile() = %#v", parsed)
	}
	_, diagnostics = ParseFile("broken.hcl", []byte("schema \"public\" {\n"))
	if len(diagnostics) == 0 || diagnostics[0].Severity == "" {
		t.Fatalf("ParseFile(broken) diagnostics = %#v", diagnostics)
	}
}

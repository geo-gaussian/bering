package command

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/geo-gaussian/bering/pkg/schema"
)

type invalidBlockDecoder struct{}

func (invalidBlockDecoder) BlockKind() string {
	return "invalid"
}

func TestSchemaFormatReadAndRegistryFailures(t *testing.T) {
	dir := t.TempDir()
	path := copyFormatFixture(t, dir, "unformatted.hcl", "schema.hcl")
	original := readFormatFixture(t, "unformatted.hcl")
	restoreReadFile := overrideHook(&schemaReadFile, func(string) ([]byte, error) {
		return nil, errors.New("read failed")
	})
	registry := testPostgresRegistry(t)
	var stdout, stderr bytes.Buffer
	if code := Execute(registry, []string{"schema", "format", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(read failure) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "cannot read schema file") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("file changed after read error")
	}
	restoreReadFile()

	invalidRegistry := testPostgresRegistry(t, func(descriptor *engine.EngineDescriptor) {
		descriptor.BlockDecoders = []engine.BlockDecoder{invalidBlockDecoder{}}
	})
	stdout.Reset()
	stderr.Reset()
	if code := Execute(invalidRegistry, []string{"schema", "format", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(registry failure) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "cannot initialise schema validators") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestSchemaFormatFormatDiagnosticsWriteNothing(t *testing.T) {
	dir := t.TempDir()
	path := copyFormatFixture(t, dir, "unformatted.hcl", "schema.hcl")
	original := readFormatFixture(t, "unformatted.hcl")
	replaceHook(t, &schemaFormatSource, func(_ []byte, filename string) ([]byte, []schema.Diagnostic) {
		return nil, []schema.Diagnostic{schemaPathDiagnostic(filename, "forced format failure")}
	})
	var stdout, stderr bytes.Buffer
	if code := executePostgres(t, []string{"schema", "format", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(format failure) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "forced format failure") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("file changed after format diagnostics")
	}
}

func TestSchemaFormatWriteErrorReportsAndPreservesFile(t *testing.T) {
	dir := t.TempDir()
	path := copyFormatFixture(t, dir, "unformatted.hcl", "schema.hcl")
	original := readFormatFixture(t, "unformatted.hcl")
	replaceHook(t, &schemaCreateTemp, func(string, string) (*os.File, error) {
		return nil, errors.New("create failed")
	})
	var stdout, stderr bytes.Buffer
	if code := executePostgres(t, []string{"schema", "format", path}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(write failure) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "cannot write schema file") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	if strings.HasPrefix(stderr.String(), "Error:") {
		t.Fatalf("diagnostics must not have an Error prefix: %q", stderr.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("file changed after write error")
	}
}

func TestSchemaFormatLoadMetadataFailure(t *testing.T) {
	dir := t.TempDir()
	path := copyFormatFixture(t, dir, "canonical.hcl", "schema.hcl")
	_, diagnostics := loadSchemaFiles([]string{path})
	if len(diagnostics) != 0 {
		t.Fatalf("loadSchemaFiles() diagnostics = %#v", diagnostics)
	}
	replaceHook(t, &schemaStatPath, func(string) (os.FileInfo, error) {
		return nil, errors.New("stat failed")
	})
	files, diagnostics := loadSchemaFiles([]string{path})
	if len(files) != 0 || len(diagnostics) != 1 ||
		!strings.Contains(diagnostics[0].Message, "cannot read schema file metadata") {
		t.Fatalf("loadSchemaFiles(stat error) = %#v, %#v", files, diagnostics)
	}
}

func TestWriteSchemaFileAtomicFailuresCleanUpTempFiles(t *testing.T) {
	sentinel := errors.New("injected failure")
	cases := []struct {
		name string
		hook func(t *testing.T, dir string)
	}{
		{
			name: "create temp",
			hook: func(t *testing.T, _ string) {
				replaceHook(t, &schemaCreateTemp, func(string, string) (*os.File, error) {
					return nil, sentinel
				})
			},
		},
		{
			name: "write",
			hook: func(t *testing.T, _ string) {
				replaceHook(t, &schemaCreateTemp, func(dir, pattern string) (*os.File, error) {
					file, err := os.CreateTemp(dir, pattern)
					if err == nil {
						_ = file.Close()
					}
					return file, err
				})
			},
		},
		{
			name: "chmod",
			hook: func(t *testing.T, _ string) {
				replaceHook(t, &schemaChmodTemp, func(*os.File, os.FileMode) error {
					return sentinel
				})
			},
		},
		{
			name: "close",
			hook: func(t *testing.T, _ string) {
				replaceHook(t, &schemaCloseTemp, func(file *os.File) error {
					_ = file.Close()
					return sentinel
				})
			},
		},
		{
			name: "rename",
			hook: func(t *testing.T, _ string) {
				replaceHook(t, &schemaRenamePath, func(string, string) error {
					return sentinel
				})
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "schema.hcl")
			if err := os.WriteFile(path, []byte("original"), 0o640); err != nil {
				t.Fatalf("write original file: %v", err)
			}
			testCase.hook(t, dir)
			err := writeSchemaFileAtomic(path, []byte("changed"), 0o640)
			if err == nil {
				t.Fatal("writeSchemaFileAtomic() error = nil, want failure")
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("read directory: %v", err)
			}
			if len(entries) != 1 || entries[0].Name() != "schema.hcl" {
				t.Fatalf("directory entries = %v, want only schema.hcl", entries)
			}
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read original file: %v", err)
			}
			if string(content) != "original" {
				t.Fatalf("original file = %q, want unchanged", content)
			}
		})
	}
}

func TestWriteSchemaFileAtomicSuccess(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "schema.hcl")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatalf("write original file: %v", err)
	}
	if err := writeSchemaFileAtomic(path, []byte("changed"), 0o640); err != nil {
		t.Fatalf("writeSchemaFileAtomic() error = %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read changed file: %v", err)
	}
	if string(content) != "changed" {
		t.Fatalf("changed file = %q, want changed", content)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat changed file: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o640 {
		t.Fatalf("changed file mode = %o, want 640", info.Mode().Perm())
	}
}

func TestDiscoverSchemaFilesEmptyDirectory(t *testing.T) {
	paths, diagnostics := discoverSchemaFiles(testPostgresRegistry(t), []string{t.TempDir()})
	if len(paths) != 0 || len(diagnostics) != 0 {
		t.Fatalf("discoverSchemaFiles(empty) = %v, %#v", paths, diagnostics)
	}
}

func TestDiscoverSchemaFilesStatFailure(t *testing.T) {
	dir := t.TempDir()
	path := copyFormatFixture(t, dir, "canonical.hcl", "schema.hcl")
	replaceHook(t, &schemaStatPath, func(string) (os.FileInfo, error) {
		return nil, errors.New("stat failed")
	})
	_, diagnostics := discoverSchemaFiles(testPostgresRegistry(t), []string{path})
	if len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "cannot access schema path") {
		t.Fatalf("discoverSchemaFiles(stat failure) diagnostics = %#v", diagnostics)
	}
}

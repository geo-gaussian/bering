package command

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func readFormatFixture(t *testing.T, name string) []byte {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("testdata", "format", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n"))
}

func copyFormatFixture(t *testing.T, dir, source, target string) string {
	t.Helper()
	path := filepath.Join(dir, target)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create fixture directory: %v", err)
	}
	if err := os.WriteFile(path, readFormatFixture(t, source), 0o640); err != nil {
		t.Fatalf("write fixture %s: %v", target, err)
	}
	return path
}

func overrideHook[T any](target *T, replacement T) func() {
	original := *target
	*target = replacement
	return func() {
		*target = original
	}
}

func replaceHook[T any](t *testing.T, target *T, replacement T) {
	t.Helper()
	t.Cleanup(overrideHook(target, replacement))
}

func TestSchemaHelpAndUnknownSubcommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := executePostgres(t, []string{"schema"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(schema) = %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "format") {
		t.Fatalf("schema help missing format command: %q", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := executePostgres(t, []string{"schema", "fmt"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(schema fmt) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), `unknown command "fmt"`) {
		t.Fatalf("stderr = %q, want unknown command error", stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := executePostgres(t, []string{"schema", "extra"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(schema extra) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "unknown command") && !strings.Contains(stderr.String(), "accepts 0 arg") {
		t.Fatalf("stderr = %q, want argument error", stderr.String())
	}
}

func TestDiscoverSchemaFilesDefaultDirectoryAndDuplicates(t *testing.T) {
	dir := t.TempDir()
	canonical := copyFormatFixture(t, dir, "canonical.hcl", "clean.hcl")
	dirty := copyFormatFixture(t, dir, "unformatted.hcl", "dirty.pg.hcl")
	copyFormatFixture(t, dir, "invalid_syntax.hcl", filepath.Join("nested", "ignored.hcl"))
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("ignored"), 0o644); err != nil {
		t.Fatalf("write ignored file: %v", err)
	}
	t.Chdir(dir)
	paths, diagnostics := discoverSchemaFiles(testPostgresRegistry(t), nil)
	if len(diagnostics) != 0 {
		t.Fatalf("discoverSchemaFiles() diagnostics = %#v", diagnostics)
	}
	want := []string{"clean.hcl", "dirty.pg.hcl"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Fatalf("discoverSchemaFiles() = %v, want %v", paths, want)
	}
	paths, diagnostics = discoverSchemaFiles(testPostgresRegistry(t), []string{
		"clean.hcl", "./clean.hcl", canonical, "dirty.pg.hcl", dirty, ".",
	})
	if len(diagnostics) != 0 {
		t.Fatalf("discoverSchemaFiles(duplicates) diagnostics = %#v", diagnostics)
	}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Fatalf("discoverSchemaFiles(duplicates) = %v, want %v", paths, want)
	}
}

func TestDiscoverSchemaFilesErrorsAndHooks(t *testing.T) {
	dir := t.TempDir()
	nonSchema := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(nonSchema, []byte("notes"), 0o644); err != nil {
		t.Fatalf("write non-schema file: %v", err)
	}
	_, diagnostics := discoverSchemaFiles(testPostgresRegistry(t), []string{filepath.Join(dir, "missing.hcl"), nonSchema})
	if len(diagnostics) != 2 {
		t.Fatalf("discoverSchemaFiles(errors) = %#v, want 2 diagnostics", diagnostics)
	}
	messages := diagnostics[0].String() + "\n" + diagnostics[1].String()
	if !strings.Contains(messages, "cannot access schema path") ||
		!strings.Contains(messages, "not a schema file") {
		t.Fatalf("unexpected diagnostics: %#v", diagnostics)
	}

	restoreReadDir := overrideHook(&schemaReadDir, func(string) ([]os.DirEntry, error) {
		return nil, errors.New("read directory failed")
	})
	_, diagnostics = discoverSchemaFiles(testPostgresRegistry(t), []string{dir})
	if len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "cannot read schema directory") {
		t.Fatalf("read directory diagnostics = %#v", diagnostics)
	}
	restoreReadDir()

	replaceHook(t, &schemaAbsPath, func(string) (string, error) {
		return "", errors.New("absolute path failed")
	})
	_, diagnostics = discoverSchemaFiles(testPostgresRegistry(t), []string{nonSchema})
	if len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "not a schema file") {
		t.Fatalf("non-schema diagnostics = %#v", diagnostics)
	}
	_, diagnostics = discoverSchemaFiles(testPostgresRegistry(t), []string{nonSchema + ".hcl"})
	if len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "cannot access schema path") {
		t.Fatalf("missing path diagnostics = %#v", diagnostics)
	}
	schemaFile := copyFormatFixture(t, dir, "canonical.hcl", "canonical.hcl")
	_, diagnostics = discoverSchemaFiles(testPostgresRegistry(t), []string{schemaFile})
	if len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "cannot resolve schema path") {
		t.Fatalf("absolute path diagnostics = %#v", diagnostics)
	}
}

func TestSchemaFormatWritesAtomicallyAndIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	dirty := copyFormatFixture(t, dir, "unformatted.hcl", "schema.hcl")
	clean := copyFormatFixture(t, dir, "second.hcl", "already.hcl")
	if runtime.GOOS != "windows" {
		if err := os.Chmod(dirty, 0o640); err != nil {
			t.Fatalf("chmod dirty file: %v", err)
		}
		if err := os.Chmod(clean, 0o640); err != nil {
			t.Fatalf("chmod clean file: %v", err)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := executePostgres(t, []string{"schema", "format", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(format) = %d, stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("format output stdout=%q stderr=%q, want empty", stdout.String(), stderr.String())
	}
	got, err := os.ReadFile(dirty)
	if err != nil {
		t.Fatalf("read formatted file: %v", err)
	}
	if !bytes.Equal(got, readFormatFixture(t, "canonical.hcl")) {
		t.Fatalf("formatted file =\n%s\nwant canonical fixture", got)
	}
	info, err := os.Stat(dirty)
	if err != nil {
		t.Fatalf("stat formatted file: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o640 {
		t.Fatalf("formatted mode = %o, want 640", info.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read output directory: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("directory entries = %v, want only schema and already files", entries)
	}
	stdout.Reset()
	stderr.Reset()
	if code := executePostgres(t, []string{"schema", "format", dirty}, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(second format) = %d, stderr: %s", code, stderr.String())
	}
	again, err := os.ReadFile(dirty)
	if err != nil {
		t.Fatalf("read reformatted file: %v", err)
	}
	if !bytes.Equal(again, got) {
		t.Fatalf("second format changed file:\n%s", again)
	}
}

func TestSchemaFormatDefaultPathAndVariables(t *testing.T) {
	dir := t.TempDir()
	dirty := copyFormatFixture(t, dir, "unformatted.hcl", "schema.hcl")
	expected := readFormatFixture(t, "canonical.hcl")
	t.Chdir(dir)
	var stdout, stderr bytes.Buffer
	code := executePostgres(t, []string{
		"schema", "format", "--var", "label=app", "--var", "enabled=false",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Execute(format --var) = %d, stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("format --var output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	got, err := os.ReadFile(dirty)
	if err != nil {
		t.Fatalf("read formatted file: %v", err)
	}
	if !bytes.Equal(got, expected) {
		t.Fatalf("formatted file =\n%s\nwant canonical fixture", got)
	}
}

func TestSchemaFormatVariableErrors(t *testing.T) {
	dir := t.TempDir()
	path := copyFormatFixture(t, dir, "unformatted.hcl", "schema.hcl")
	original := readFormatFixture(t, "unformatted.hcl")
	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "malformed", args: []string{"--var", "label"}, want: "expected name=value"},
		{name: "duplicate", args: []string{"--var", "label=a", "--var", "label=b"}, want: "duplicate --var"},
		{name: "unknown", args: []string{"--var", "missing=x"}, want: "unknown variable override"},
		{name: "conversion", args: []string{"--var", "enabled=not-bool"}, want: "invalid value for variable"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			arguments := append([]string{"schema", "format"}, testCase.args...)
			arguments = append(arguments, path)
			if code := executePostgres(t, arguments, &stdout, &stderr); code != 1 {
				t.Fatalf("Execute() = %d, want 1", code)
			}
			if !strings.Contains(stderr.String(), testCase.want) {
				t.Fatalf("stderr = %q, want %q", stderr.String(), testCase.want)
			}
			if strings.HasPrefix(stderr.String(), "Error:") {
				t.Fatalf("diagnostics must not have an Error prefix: %q", stderr.String())
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read file: %v", err)
			}
			if !bytes.Equal(got, original) {
				t.Fatalf("file changed on error:\n%s", got)
			}
		})
	}
}

func TestSchemaFormatInvalidInputsWriteNothing(t *testing.T) {
	cases := []struct {
		name    string
		fixture string
		want    string
	}{
		{name: "syntax", fixture: "invalid_syntax.hcl", want: "invalid.hcl:"},
		{name: "semantic", fixture: "invalid_semantic.hcl", want: `references unknown schema "missing"`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			invalid := copyFormatFixture(t, dir, testCase.fixture, "invalid.hcl")
			dirty := copyFormatFixture(t, dir, "unformatted.hcl", "dirty.hcl")
			originalDirty := readFormatFixture(t, "unformatted.hcl")
			var stdout, stderr bytes.Buffer
			if code := executePostgres(t, []string{"schema", "format", dir}, &stdout, &stderr); code != 1 {
				t.Fatalf("Execute() = %d, want 1", code)
			}
			if !strings.Contains(stderr.String(), testCase.want) {
				t.Fatalf("stderr = %q, want %q", stderr.String(), testCase.want)
			}
			if strings.HasPrefix(stderr.String(), "Error:") {
				t.Fatalf("diagnostics must not have an Error prefix: %q", stderr.String())
			}
			got, err := os.ReadFile(dirty)
			if err != nil {
				t.Fatalf("read dirty file: %v", err)
			}
			if !bytes.Equal(got, originalDirty) {
				t.Fatalf("dirty file changed despite invalid input:\n%s", got)
			}
			invalidGot, err := os.ReadFile(invalid)
			if err != nil {
				t.Fatalf("read invalid file: %v", err)
			}
			if !bytes.Equal(invalidGot, readFormatFixture(t, testCase.fixture)) {
				t.Fatal("invalid file was changed")
			}
		})
	}
}

func TestSchemaFormatCheckMode(t *testing.T) {
	dir := t.TempDir()
	dirty := copyFormatFixture(t, dir, "unformatted.hcl", "dirty.hcl")
	clean := copyFormatFixture(t, dir, "second.hcl", "clean.hcl")
	var stdout, stderr bytes.Buffer
	if code := executePostgres(t, []string{"schema", "format", "--check", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(--check dirty) = %d, want 1", code)
	}
	if stdout.String() != dirty+"\n" {
		t.Fatalf("--check stdout = %q, want %q", stdout.String(), dirty+"\n")
	}
	if stderr.Len() != 0 {
		t.Fatalf("--check stderr = %q, want empty", stderr.String())
	}
	got, err := os.ReadFile(dirty)
	if err != nil {
		t.Fatalf("read dirty file: %v", err)
	}
	if !bytes.Equal(got, readFormatFixture(t, "unformatted.hcl")) {
		t.Fatal("--check modified dirty file")
	}
	stdout.Reset()
	stderr.Reset()
	if code := executePostgres(t, []string{"schema", "format", "--check", clean}, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(--check clean) = %d, stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("--check clean output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestSchemaFormatEmptyDirectory(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := executePostgres(t, []string{"schema", "format", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(empty dir) = %d, stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("empty dir output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestSchemaFormatPathErrors(t *testing.T) {
	dir := t.TempDir()
	textPath := filepath.Join(dir, "plain.txt")
	if err := os.WriteFile(textPath, []byte("text"), 0o644); err != nil {
		t.Fatalf("write text file: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := executePostgres(t, []string{"schema", "format", textPath}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(text file) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "not a schema file") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	missing := filepath.Join(dir, "missing.hcl")
	if code := executePostgres(t, []string{"schema", "format", missing}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(missing file) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "cannot access schema path") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

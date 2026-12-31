package command

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/engines/postgres"
	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
)

type fakeSchemaInspector struct {
	database schema.Database
	err      error
	requests []engine.InspectRequest
}

func (f *fakeSchemaInspector) Inspect(
	_ context.Context, request engine.InspectRequest,
) (schema.Database, error) {
	f.requests = append(f.requests, request)
	return f.database, f.err
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("writer failed")
}

func inspectedDatabase(t *testing.T) schema.Database {
	t.Helper()
	address, err := schema.NewAddress("schema", "public")
	if err != nil {
		t.Fatalf("NewAddress() error = %v", err)
	}
	value := relational.Schema{
		Name: "public", Comment: "Public schema",
		Tables: []relational.Table{{
			Schema: "public", Name: "users", Comment: "Application users",
			Columns: []relational.Column{
				{
					Name: "id", Type: relational.TypeRef{Name: "bigint"},
					Nullable: false, Comment: "Primary key",
				},
				{
					Name:     "email",
					Type:     relational.TypeRef{Name: "character varying", Modifiers: []string{"255"}},
					Nullable: true,
				},
			},
			PrimaryKey: &relational.PrimaryKey{Name: "users_pkey", Columns: []string{"id"}},
		}},
	}
	return schema.Database{Schemas: []schema.Object{
		postgres.Object{Addr: address, Value: value},
	}}
}

func readInspectFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "inspect", "canonical.hcl"))
	if err != nil {
		t.Fatalf("read inspect fixture: %v", err)
	}
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

func TestSchemaInspectWritesCanonicalOutputToStdout(t *testing.T) {
	inspector := &fakeSchemaInspector{database: inspectedDatabase(t)}
	replaceHook(t, &schemaInspector, engine.Inspector(inspector))
	connectionURL := "postgres://user:secret@localhost:5432/app"
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"schema", "inspect", "--url", connectionURL}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Execute(inspect) = %d, stderr: %s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !bytes.Equal(stdout.Bytes(), readInspectFixture(t)) {
		t.Fatalf("stdout = %q, want canonical fixture", stdout.String())
	}
	if len(inspector.requests) != 1 || inspector.requests[0].URL != connectionURL {
		t.Fatalf("inspect requests = %#v", inspector.requests)
	}
}

func TestSchemaInspectWritesOutputFileAtomically(t *testing.T) {
	inspector := &fakeSchemaInspector{database: inspectedDatabase(t)}
	replaceHook(t, &schemaInspector, engine.Inspector(inspector))
	dir := t.TempDir()
	output := filepath.Join(dir, "schema.pg.hcl")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"schema", "inspect", "--url", "postgres://localhost/app", "--output", output,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Execute(inspect --output) = %d, stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("output diagnostics stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if !bytes.Equal(data, readInspectFixture(t)) {
		t.Fatalf("output file = %q, want canonical fixture", data)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read output directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "schema.pg.hcl" {
		t.Fatalf("output directory entries = %v", entries)
	}
}

func TestSchemaInspectOutputErrors(t *testing.T) {
	inspector := &fakeSchemaInspector{database: inspectedDatabase(t)}
	replaceHook(t, &schemaInspector, engine.Inspector(inspector))
	t.Run("missing parent directory", func(t *testing.T) {
		dir := t.TempDir()
		output := filepath.Join(dir, "missing", "schema.hcl")
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"schema", "inspect", "--url", "postgres://localhost/app", "--output", output,
		}, &stdout, &stderr)
		if code != 1 || !strings.Contains(stderr.String(), "write schema output") {
			t.Fatalf("Execute(inspect) = %d, stderr: %q", code, stderr.String())
		}
		if stdout.Len() != 0 {
			t.Fatalf("stdout = %q, want empty", stdout.String())
		}
		if _, err := os.Stat(filepath.Join(dir, "missing")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("missing directory was created or stat failed: %v", err)
		}
	})
	t.Run("stdout writer failure", func(t *testing.T) {
		var stderr bytes.Buffer
		code := Execute([]string{
			"schema", "inspect", "--url", "postgres://localhost/app",
		}, failingWriter{}, &stderr)
		if code != 1 || !strings.Contains(stderr.String(), "write schema output") {
			t.Fatalf("Execute(inspect) = %d, stderr: %q", code, stderr.String())
		}
	})
}

func TestSchemaInspectURLValidation(t *testing.T) {
	inspector := &fakeSchemaInspector{database: inspectedDatabase(t)}
	replaceHook(t, &schemaInspector, engine.Inspector(inspector))
	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "missing", args: []string{"schema", "inspect"}, want: "--url is required"},
		{name: "empty", args: []string{"schema", "inspect", "--url", "   "}, want: "--url is required"},
		{
			name: "unsupported scheme",
			args: []string{"schema", "inspect", "--url", "mysql://user:supersecret@host/app"},
			want: "unsupported URL scheme",
		},
		{
			name: "malformed URL",
			args: []string{"schema", "inspect", "--url", "postgres://user:supersecret@host/%zz"},
			want: "invalid --url",
		},
		{
			name: "missing scheme",
			args: []string{"schema", "inspect", "--url", "localhost/app"},
			want: "missing URL scheme",
		},
		{
			name: "extra argument",
			args: []string{"schema", "inspect", "--url", "postgres://localhost/app", "extra"},
			want: "unknown command",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Execute(testCase.args, &stdout, &stderr); code != 1 {
				t.Fatalf("Execute(%v) = %d, want 1", testCase.args, code)
			}
			if !strings.Contains(stderr.String(), testCase.want) {
				t.Fatalf("stderr = %q, want %q", stderr.String(), testCase.want)
			}
			if strings.Contains(stderr.String(), "supersecret") {
				t.Fatalf("stderr leaked secret: %q", stderr.String())
			}
		})
	}
	if len(inspector.requests) != 0 {
		t.Fatalf("inspector called for invalid URLs: %#v", inspector.requests)
	}
}

func TestSchemaInspectInspectorAndRegistryFailures(t *testing.T) {
	t.Run("inspector error redacted", func(t *testing.T) {
		inspector := &fakeSchemaInspector{
			err: errors.New("connect failed postgres://user:supersecret@host/app?password=hidden"),
		}
		replaceHook(t, &schemaInspector, engine.Inspector(inspector))
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"schema", "inspect", "--url", "postgres://user:supersecret@host/app",
		}, &stdout, &stderr)
		if code != 1 || !strings.Contains(stderr.String(), "<redacted>") {
			t.Fatalf("Execute(inspect) = %d, stderr: %q", code, stderr.String())
		}
		if strings.Contains(stderr.String(), "supersecret") ||
			strings.Contains(stderr.String(), "hidden") {
			t.Fatalf("stderr leaked credentials: %q", stderr.String())
		}
		if stdout.Len() != 0 {
			t.Fatalf("stdout = %q, want empty", stdout.String())
		}
	})
	t.Run("invalid inspected database", func(t *testing.T) {
		inspector := &fakeSchemaInspector{database: schema.Database{Schemas: []schema.Object{nil}}}
		replaceHook(t, &schemaInspector, engine.Inspector(inspector))
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"schema", "inspect", "--url", "postgres://localhost/app",
		}, &stdout, &stderr)
		if code != 1 || !strings.Contains(stderr.String(), "unsupported schema object") {
			t.Fatalf("Execute(inspect) = %d, stderr: %q", code, stderr.String())
		}
	})
	t.Run("registry error", func(t *testing.T) {
		replaceHook(t, &schemaBlockDecoders, func() []engine.BlockDecoder {
			return []engine.BlockDecoder{nil}
		})
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"schema", "inspect", "--url", "postgres://localhost/app",
		}, &stdout, &stderr)
		if code != 1 || !strings.Contains(stderr.String(), "cannot initialise schema engines") {
			t.Fatalf("Execute(inspect) = %d, stderr: %q", code, stderr.String())
		}
	})
	t.Run("engine without inspector", func(t *testing.T) {
		replaceHook(t, &schemaInspector, engine.Inspector(nil))
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"schema", "inspect", "--url", "postgres://localhost/app",
		}, &stdout, &stderr)
		if code != 1 || !strings.Contains(stderr.String(), "does not support inspection") {
			t.Fatalf("Execute(inspect) = %d, stderr: %q", code, stderr.String())
		}
	})
}

func TestSchemaInspectOutputNotWrittenOnInspectorError(t *testing.T) {
	inspector := &fakeSchemaInspector{err: errors.New("inspection failed")}
	replaceHook(t, &schemaInspector, engine.Inspector(inspector))
	dir := t.TempDir()
	output := filepath.Join(dir, "schema.hcl")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"schema", "inspect", "--url", "postgres://localhost/app", "--output", output,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("Execute(inspect) = %d, stdout: %q", code, stdout.String())
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("output file exists or stat failed: %v", err)
	}
}

func TestSchemaHelpIncludesInspect(t *testing.T) {
	command := newSchemaCommand()
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetArgs(nil)
	if err := command.Execute(); err != nil {
		t.Fatalf("schema Execute() error = %v", err)
	}
	if !strings.Contains(out.String(), "inspect") {
		t.Fatalf("schema help missing inspect: %q", out.String())
	}
}

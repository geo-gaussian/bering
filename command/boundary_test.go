package command

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/engines/postgres"
	"github.com/geo-gaussian/bering/pkg/engine"
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

const boundaryModule = "github.com/geo-gaussian/bering"

type boundaryObject struct{ address schema.Address }

func (o boundaryObject) Address() schema.Address { return o.address }

type boundaryDecoder struct{}

func (boundaryDecoder) BlockKind() string { return "widget" }

func (boundaryDecoder) DecodeBlock(
	_ beringhcl.BlockContext, block *hclsyntax.Block,
) ([]schema.Object, []schema.Diagnostic) {
	address, err := schema.NewAddress("widget", block.Labels[0])
	if err != nil {
		return nil, []schema.Diagnostic{{Severity: schema.SeverityError, Message: err.Error()}}
	}
	return []schema.Object{boundaryObject{address: address}}, nil
}

type boundaryValidator struct{ calls int }

func (v *boundaryValidator) ValidateDirectory(*schema.SchemaDirectory) []schema.Diagnostic {
	v.calls++
	return nil
}

type boundaryInspector struct {
	request  engine.InspectRequest
	database schema.Database
}

func (i *boundaryInspector) Inspect(
	_ context.Context, request engine.InspectRequest,
) (schema.Database, error) {
	i.request = request
	return i.database, nil
}

type boundaryRenderer struct{ calls int }

func (r *boundaryRenderer) RenderDatabase(schema.Database) ([]byte, error) {
	r.calls++
	return []byte("widget \"demo\" {}\n"), nil
}

func boundaryRegistry(
	t *testing.T, validator engine.SchemaValidator,
	inspector engine.Inspector, renderer engine.DatabaseRenderer,
) *engine.Registry {
	t.Helper()
	registry := engine.NewRegistry()
	descriptor := engine.EngineDescriptor{
		Name: "fake", Schemes: []string{"fake"}, FileSuffixes: []string{".fake"},
		Dialect: "Fake", BlockDecoders: []engine.BlockDecoder{boundaryDecoder{}},
		Validator: validator, Inspector: inspector, Renderer: renderer,
	}
	if err := registry.Register(descriptor); err != nil {
		t.Fatalf("Register(fake) error = %v", err)
	}
	return registry
}

func TestCorePackagesDoNotImportEngineImplementationsOrPGX(t *testing.T) {
	for _, pkg := range []string{
		boundaryModule + "/pkg/schema", boundaryModule + "/pkg/engine",
		boundaryModule + "/pkg/hcl", boundaryModule + "/command",
	} {
		output, err := exec.Command(
			"go", "list", "-f", `{{join .Imports "\n"}}`, pkg,
		).CombinedOutput()
		if err != nil {
			t.Fatalf("go list %s: %v\n%s", pkg, err, output)
		}
		for _, imported := range strings.Fields(string(output)) {
			if strings.HasPrefix(imported, boundaryModule+"/engines/") ||
				imported == "github.com/jackc/pgx/v5" ||
				strings.HasPrefix(imported, "github.com/jackc/pgx/") {
				t.Fatalf("%s must not import %s", pkg, imported)
			}
		}
	}
}

func TestFakeEngineThroughCLI(t *testing.T) {
	validator := &boundaryValidator{}
	address, err := schema.NewAddress("widget", "demo")
	if err != nil {
		t.Fatalf("NewAddress() error = %v", err)
	}
	inspector := &boundaryInspector{database: schema.Database{
		Schemas: []schema.Object{boundaryObject{address: address}},
	}}
	renderer := &boundaryRenderer{}
	registry := boundaryRegistry(t, validator, inspector, renderer)
	path := filepath.Join(t.TempDir(), "schema.fake")
	if err := os.WriteFile(path, []byte("widget   \"demo\" {}\n"), 0o644); err != nil {
		t.Fatalf("write fake schema: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := Execute(registry, []string{"schema", "format", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(format) = %d, stderr: %s", code, stderr.String())
	}
	formatted, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read formatted schema: %v", err)
	}
	if validator.calls != 1 || string(formatted) != "widget \"demo\" {}\n" ||
		stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("format validator=%d content=%q stdout=%q stderr=%q",
			validator.calls, formatted, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := Execute(registry, []string{
		"schema", "inspect", "--url", "fake://target/app",
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(inspect) = %d, stderr: %s", code, stderr.String())
	}
	if stdout.String() != "widget \"demo\" {}\n" || stderr.Len() != 0 ||
		inspector.request.URL != "fake://target/app" || renderer.calls != 1 {
		t.Fatalf("inspect stdout=%q stderr=%q request=%#v renders=%d",
			stdout.String(), stderr.String(), inspector.request, renderer.calls)
	}
}

func TestEngineSelectionErrorsThroughCLI(t *testing.T) {
	registry := boundaryRegistry(t, nil, nil, nil)
	unknownPath := filepath.Join(t.TempDir(), "schema.unknown")
	if err := os.WriteFile(unknownPath, []byte("widget \"demo\" {}\n"), 0o644); err != nil {
		t.Fatalf("write unknown schema: %v", err)
	}
	empty := engine.NewRegistry()
	cases := []struct {
		name     string
		registry *engine.Registry
		args     []string
		wants    []string
	}{
		{"unknown suffix", registry, []string{"schema", "format", unknownPath},
			[]string{"not a schema file", ".fake"}},
		{"unknown scheme", registry, []string{"schema", "inspect", "--url", "unknown://host/db"},
			[]string{"unsupported URL scheme", "fake"}},
		{"missing inspector", registry, []string{"schema", "inspect", "--url", "fake://host/db"},
			[]string{"does not support inspection"}},
		{"empty inspect registry", empty, []string{"schema", "inspect", "--url", "fake://host/db"},
			[]string{"no engines are registered"}},
		{"empty format registry", empty, []string{"schema", "format", unknownPath},
			[]string{"no engine file suffixes are registered"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Execute(testCase.registry, testCase.args, &stdout, &stderr); code != 1 {
				t.Fatalf("Execute() = %d, want 1", code)
			}
			for _, want := range testCase.wants {
				if !strings.Contains(stderr.String(), want) {
					t.Fatalf("stderr = %q, want %q", stderr.String(), want)
				}
			}
		})
	}
}

func TestSchemaBlockRegistryRejectsUnresolvedFile(t *testing.T) {
	_, _, diagnostics := schemaBlockRegistry(engine.NewRegistry(), []loadedSchemaFile{{
		path: "schema.fake",
	}})
	if len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "no engine file suffixes") {
		t.Fatalf("schemaBlockRegistry() diagnostics = %#v", diagnostics)
	}
}

func testPostgresRegistry(
	t *testing.T, changes ...func(*engine.EngineDescriptor),
) *engine.Registry {
	t.Helper()
	descriptor := postgres.Descriptor()
	for _, change := range changes {
		change(&descriptor)
	}
	registry := engine.NewRegistry()
	if err := registry.Register(descriptor); err != nil {
		t.Fatalf("register test postgres engine: %v", err)
	}
	return registry
}

func testPostgresInspectorRegistry(t *testing.T, inspector engine.Inspector) *engine.Registry {
	t.Helper()
	return testPostgresRegistry(t, func(descriptor *engine.EngineDescriptor) {
		descriptor.Inspector = inspector
	})
}

func executePostgres(t *testing.T, args []string, stdout, stderr io.Writer) int {
	t.Helper()
	return Execute(testPostgresRegistry(t), args, stdout, stderr)
}

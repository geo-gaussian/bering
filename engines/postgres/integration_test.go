package postgres

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/geo-gaussian/bering/internal/testdb"
	"github.com/geo-gaussian/bering/pkg/engine"
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/redact"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/jackc/pgx/v5"
)

func integrationFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "integration", name))
	if err != nil {
		t.Fatalf("read integration fixture %s: %v", name, err)
	}
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

func inspectIntegration(t *testing.T, ctx context.Context, connectionURL string) ([]relational.Schema, []byte) {
	t.Helper()
	database, err := (Inspector{}).Inspect(ctx, engine.InspectRequest{URL: connectionURL})
	if err != nil {
		t.Fatalf("Inspect() error = %s", redact.Text(err.Error()))
	}
	schemas, err := SchemasFromDatabase(database)
	if err != nil {
		t.Fatalf("SchemasFromDatabase() error = %v", err)
	}
	return schemas, beringhcl.WriteSchemas(schemas)
}

func decodeIntegrationHCL(t *testing.T, source []byte) []relational.Schema {
	t.Helper()
	parsed, diagnostics := beringhcl.ParseFile("core.golden.hcl", source)
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	files := []beringhcl.ParsedFile{parsed}
	evaluated := beringhcl.Evaluate(files, nil)
	if len(evaluated.Diagnostics) != 0 {
		t.Fatalf("Evaluate() diagnostics = %#v", evaluated.Diagnostics)
	}
	registry := beringhcl.NewBlockRegistry()
	if err := registry.RegisterEngine(engine.EngineDescriptor{
		Name: "postgres", BlockDecoders: BlockDecoders(),
	}); err != nil {
		t.Fatalf("RegisterEngine() error = %v", err)
	}
	decoded := registry.DecodeFiles(files, evaluated)
	if len(decoded.Diagnostics) != 0 {
		t.Fatalf("DecodeFiles() diagnostics = %#v", decoded.Diagnostics)
	}
	if diagnostics := ValidateDirectory(decoded.Directory); len(diagnostics) != 0 {
		t.Fatalf("ValidateDirectory() diagnostics = %#v", diagnostics)
	}
	indexes := make(map[string]int)
	var schemas []relational.Schema
	for _, raw := range decoded.Directory.Objects {
		object := raw.(Object)
		switch value := object.Value.(type) {
		case relational.Schema:
			indexes[value.Name] = len(schemas)
			schemas = append(schemas, value)
		case relational.Table:
			index := indexes[value.Schema]
			schemas[index].Tables = append(schemas[index].Tables, value)
		case relational.Sequence:
			index := indexes[value.Schema]
			schemas[index].Sequences = append(schemas[index].Sequences, value)
		case relational.Extension:
			index := indexes[value.Schema]
			schemas[index].Extensions = append(schemas[index].Extensions, value)
		case relational.EnumType:
			index := indexes[value.Schema]
			schemas[index].EnumTypes = append(schemas[index].EnumTypes, value)
		default:
			t.Fatalf("unexpected decoded object %T", object.Value)
		}
	}
	return schemas
}

func TestCoreSchemaInspectionIntegration(t *testing.T) {
	connectionURL := testdb.RequireDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	connection, err := pgx.Connect(ctx, connectionURL)
	if err != nil {
		t.Fatalf("connect integration database: %s", redact.Text(err.Error()))
	}
	defer connection.Close(context.Background())
	seed := integrationFixture(t, "core.sql")
	if _, err := connection.PgConn().Exec(ctx, string(seed)).ReadAll(); err != nil {
		t.Fatalf("seed integration database: %s", redact.Text(err.Error()))
	}
	golden := integrationFixture(t, "core.golden.hcl")
	inspectedSchemas, first := inspectIntegration(t, ctx, connectionURL)
	if !bytes.Equal(first, golden) {
		t.Fatalf("inspect output =\n%s\nwant golden\n%s", first, golden)
	}
	if formatted, diagnostics := beringhcl.Format(first, "core.golden.hcl"); len(diagnostics) != 0 ||
		!bytes.Equal(formatted, first) {
		t.Fatalf("canonical output is not formatter-stable: %#v\n%s", diagnostics, formatted)
	}
	_, second := inspectIntegration(t, ctx, connectionURL)
	if !bytes.Equal(second, first) {
		t.Fatalf("repeated inspection differs:\n%s\nwant\n%s", second, first)
	}
	decoded := decodeIntegrationHCL(t, golden)
	if rendered := beringhcl.WriteSchemas(decoded); !bytes.Equal(rendered, golden) {
		t.Fatalf("reloaded HCL rendered as\n%s\nwant golden\n%s", rendered, golden)
	}
	if !reflect.DeepEqual(decoded, inspectedSchemas) {
		t.Fatalf("reloaded semantic model = %#v\nwant inspected %#v", decoded, inspectedSchemas)
	}
}

package postgres

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/engine"
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/jackc/pgx/v5"
)

func TestInspectorInspectLifecycle(t *testing.T) {
	transaction := &fakeCatalogTransaction{}
	connection := &fakeCatalogConnection{transaction: transaction}
	installConnectHook(t, func(
		context.Context, *pgx.ConnConfig,
	) (catalogConnection, error) {
		return connection, nil
	})
	database, err := (Inspector{}).Inspect(context.Background(), engine.InspectRequest{
		URL: "postgres://user:secret@localhost/app",
	})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if len(database.Schemas) != 0 {
		t.Fatalf("Inspect() schemas = %#v, want empty before catalog tasks", database.Schemas)
	}
	if connection.beginCallCount != 1 || transaction.rollbackCallCount != 1 || connection.closeCallCount != 1 {
		t.Fatalf(
			"BeginTx=%d Rollback=%d Close=%d",
			connection.beginCallCount, transaction.rollbackCallCount, connection.closeCallCount,
		)
	}
}

func TestInspectorInspectErrors(t *testing.T) {
	_, err := (Inspector{}).Inspect(
		context.Background(), engine.InspectRequest{URL: "mysql://host/db"},
	)
	if !errors.Is(err, ErrInvalidConnectionURL) {
		t.Fatalf("Inspect(invalid URL) error = %v, want ErrInvalidConnectionURL", err)
	}
	installConnectHook(t, func(
		context.Context, *pgx.ConnConfig,
	) (catalogConnection, error) {
		return nil, errors.New("connect failed postgres://user:secret@host/db")
	})
	if _, err := (Inspector{}).Inspect(context.Background(), engine.InspectRequest{
		URL: "postgres://user:secret@host/db",
	}); err == nil {
		t.Fatal("Inspect(connect failure) error = nil, want error")
	}
}

func TestSchemasFromDatabase(t *testing.T) {
	address, err := schema.NewAddress("schema", "public")
	if err != nil {
		t.Fatalf("NewAddress() error = %v", err)
	}
	value := relational.Schema{Name: "public"}
	schemas, err := SchemasFromDatabase(schema.Database{
		Schemas: []schema.Object{Object{Addr: address, Value: value, Range: hcl.Range{}}},
	})
	if err != nil || len(schemas) != 1 || !reflect.DeepEqual(schemas[0], value) {
		t.Fatalf("SchemasFromDatabase() = %#v, %v", schemas, err)
	}
	if _, err := SchemasFromDatabase(schema.Database{Schemas: []schema.Object{nil}}); err == nil ||
		!strings.Contains(err.Error(), "unsupported schema object") {
		t.Fatalf("SchemasFromDatabase(nil object) error = %v", err)
	}
	if _, err := SchemasFromDatabase(schema.Database{Schemas: []schema.Object{
		Object{Addr: address, Value: "not a schema"},
	}}); err == nil || !strings.Contains(err.Error(), "unsupported schema value") {
		t.Fatalf("SchemasFromDatabase(bad value) error = %v", err)
	}
	rendered, err := (Renderer{}).RenderDatabase(schema.Database{
		Schemas: []schema.Object{Object{Addr: address, Value: value}},
	})
	if err != nil || !bytes.Equal(rendered, beringhcl.WriteSchemas([]relational.Schema{value})) {
		t.Fatalf("RenderDatabase() = %q, %v", rendered, err)
	}
	if _, err := (Renderer{}).RenderDatabase(schema.Database{
		Schemas: []schema.Object{nil},
	}); err == nil || !strings.Contains(err.Error(), "unsupported schema object") {
		t.Fatalf("RenderDatabase(bad object) error = %v", err)
	}
}

func TestDescriptorAndRegister(t *testing.T) {
	descriptor := Descriptor()
	if descriptor.Name != "postgres" || descriptor.Dialect != "postgresql" ||
		!reflect.DeepEqual(descriptor.Schemes, []string{"postgres", "postgresql"}) ||
		!reflect.DeepEqual(descriptor.FileSuffixes, []string{".hcl", ".pg.hcl"}) {
		t.Fatalf("Descriptor() = %#v", descriptor)
	}
	if descriptor.Capabilities != (engine.Capabilities{Transactional: true, InspectComplete: true}) {
		t.Fatalf("Descriptor() capabilities = %#v", descriptor.Capabilities)
	}
	if len(descriptor.BlockDecoders) != 5 || descriptor.Inspector == nil ||
		descriptor.Validator == nil || descriptor.Renderer == nil {
		t.Fatalf("Descriptor() missing hooks: %#v", descriptor)
	}
	registry := engine.NewRegistry()
	if err := Register(registry); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if _, ok := registry.Lookup("postgres"); !ok {
		t.Fatal("registered postgres engine not found by name")
	}
	if _, ok := registry.LookupScheme("postgresql"); !ok {
		t.Fatal("registered postgres engine not found by scheme")
	}
	if _, ok := registry.LookupSuffix(".pg.hcl"); !ok {
		t.Fatal("registered postgres engine not found by suffix")
	}
	if err := Register(registry); !errors.Is(err, engine.ErrDuplicateEngine) {
		t.Fatalf("second Register() error = %v, want ErrDuplicateEngine", err)
	}
}

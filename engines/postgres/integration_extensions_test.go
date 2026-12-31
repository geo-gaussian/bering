package postgres

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/geo-gaussian/bering/internal/testdb"
	"github.com/geo-gaussian/bering/pkg/engine"
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/redact"
	"github.com/jackc/pgx/v5"
)

func extensionIntegrationFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "integration-extensions", name))
	if err != nil {
		t.Fatalf("read integration-extensions fixture %s: %v", name, err)
	}
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

func TestExtensionsAndSequencesInspectionIntegration(t *testing.T) {
	connectionURL := testdb.RequireDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	connection, err := pgx.Connect(ctx, connectionURL)
	if err != nil {
		t.Fatalf("connect integration database: %s", redact.Text(err.Error()))
	}
	defer connection.Close(context.Background())
	seed := extensionIntegrationFixture(t, "extensions.sql")
	if _, err := connection.PgConn().Exec(ctx, string(seed)).ReadAll(); err != nil {
		t.Fatalf("seed extensions integration database: %s", redact.Text(err.Error()))
	}
	golden := extensionIntegrationFixture(t, "extensions.golden.hcl")
	inspectedSchemas, first := inspectIntegration(t, ctx, connectionURL)
	if !bytes.Equal(first, golden) {
		t.Fatalf("inspect output =\n%s\nwant golden\n%s", first, golden)
	}
	if formatted, diagnostics := beringhcl.Format(first, "extensions.golden.hcl"); len(diagnostics) != 0 ||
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

func TestUnsupportedObjectsInspectionIntegration(t *testing.T) {
	connectionURL := testdb.RequireDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	connection, err := pgx.Connect(ctx, connectionURL)
	if err != nil {
		t.Fatalf("connect integration database: %s", redact.Text(err.Error()))
	}
	defer connection.Close(context.Background())
	seed := extensionIntegrationFixture(t, "unsupported.sql")
	if _, err := connection.PgConn().Exec(ctx, string(seed)).ReadAll(); err != nil {
		t.Fatalf("seed unsupported integration database: %s", redact.Text(err.Error()))
	}
	defer func() {
		cleanup := "DROP EVENT TRIGGER IF EXISTS bering_ddl_audit; " +
			"DROP SCHEMA IF EXISTS bering_unsupported CASCADE; " +
			"DROP SCHEMA IF EXISTS public CASCADE;"
		if _, cleanupErr := connection.PgConn().Exec(context.Background(), cleanup).ReadAll(); cleanupErr != nil {
			t.Errorf("clean unsupported integration database: %s", redact.Text(cleanupErr.Error()))
		}
	}()
	database, err := (Inspector{}).Inspect(ctx, engine.InspectRequest{URL: connectionURL})
	if !errors.Is(err, ErrUnsupportedObjects) {
		t.Fatalf("Inspect() error = %v, want ErrUnsupportedObjects", err)
	}
	if len(database.Schemas) != 0 {
		t.Fatalf("Inspect() returned partial database: %#v", database.Schemas)
	}
	var unsupported *UnsupportedObjectsError
	if !errors.As(err, &unsupported) {
		t.Fatalf("Inspect() error = %T, want *UnsupportedObjectsError", err)
	}
	expectedText := strings.TrimSpace(string(extensionIntegrationFixture(t, "unsupported.golden.txt")))
	expected := strings.Split(expectedText, "\n")
	actual := make([]string, len(unsupported.Objects))
	for index, object := range unsupported.Objects {
		actual[index] = object.String()
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unsupported objects = %#v\nwant %#v", actual, expected)
	}
	wantMessage := ErrUnsupportedObjects.Error() + ": " + strings.Join(expected, "; ")
	if err.Error() != wantMessage {
		t.Fatalf("error = %q, want %q", err.Error(), wantMessage)
	}
}

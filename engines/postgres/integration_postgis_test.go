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
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/redact"
	"github.com/jackc/pgx/v5"
)

func postGISIntegrationFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "integration-postgis", name))
	if err != nil {
		t.Fatalf("read integration-postgis fixture %s: %v", name, err)
	}
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
}

func TestPostGISInspectionIntegration(t *testing.T) {
	connectionURL := testdb.RequirePostGIS(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	connection, err := pgx.Connect(ctx, connectionURL)
	if err != nil {
		t.Fatalf("connect PostGIS integration database: %s", redact.Text(err.Error()))
	}
	defer connection.Close(context.Background())
	seed := postGISIntegrationFixture(t, "postgis.sql")
	if _, err := connection.PgConn().Exec(ctx, string(seed)).ReadAll(); err != nil {
		t.Fatalf("seed PostGIS integration database: %s", redact.Text(err.Error()))
	}
	golden := postGISIntegrationFixture(t, "postgis.golden.hcl")
	inspectedSchemas, first := inspectIntegration(t, ctx, connectionURL)
	if !bytes.Equal(first, golden) {
		t.Fatalf("inspect output =\n%s\nwant golden\n%s", first, golden)
	}
	if formatted, diagnostics := beringhcl.Format(first, "postgis.golden.hcl"); len(diagnostics) != 0 ||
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

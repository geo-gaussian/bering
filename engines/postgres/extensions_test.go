package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
)

type extensionFixtureRow struct {
	Schema  string `json:"schema"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Comment string `json:"comment"`
}

func loadExtensionFixture(t *testing.T) []catalogExtensionRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "catalog", "extensions.json"))
	if err != nil {
		t.Fatalf("read extensions fixture: %v", err)
	}
	var fixture []extensionFixtureRow
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode extensions fixture: %v", err)
	}
	rows := make([]catalogExtensionRow, len(fixture))
	for index, row := range fixture {
		rows[index] = catalogExtensionRow{
			Schema: row.Schema, Name: row.Name, Version: row.Version, Comment: row.Comment,
		}
	}
	return rows
}

func extensionFixtureSession(rows []catalogExtensionRow) *fakeCatalogSession {
	fixtureRows := make([][]any, len(rows))
	for index, row := range rows {
		fixtureRows[index] = []any{row.Schema, row.Name, row.Version, row.Comment}
	}
	return &fakeCatalogSession{responses: map[string]fakeCatalogResult{
		catalogExtensionsQuery: {rows: &fakeRows{rows: fixtureRows}},
	}}
}

func TestInspectExtensionsFixture(t *testing.T) {
	rows := loadExtensionFixture(t)
	schemas := expectedCatalogModel()
	if err := inspectExtensions(context.Background(), extensionFixtureSession(rows), schemas); err != nil {
		t.Fatalf("inspectExtensions() error = %v", err)
	}
	want := []relational.Extension{
		{Schema: "public", Name: "hstore", Version: "1.8"},
		{Schema: "public", Name: "postgis", Version: "3.5.0", Comment: `Spatial "types"`},
	}
	if !reflect.DeepEqual(schemas[2].Extensions, want) {
		t.Fatalf("public extensions = %#v\nwant %#v", schemas[2].Extensions, want)
	}
	if len(schemas[0].Extensions) != 0 {
		t.Fatalf("app extensions = %#v, want none", schemas[0].Extensions)
	}
}

func TestInspectExtensionsErrors(t *testing.T) {
	t.Run("query error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogExtensionsQuery: {err: errors.New("extension query failed")},
		}}
		err := inspectExtensions(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect extensions") {
			t.Fatalf("inspectExtensions() error = %v", err)
		}
	})
	t.Run("scan error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogExtensionsQuery: {
				rows: &fakeRows{rows: [][]any{{"public"}}, scanErr: errors.New("scan failed")},
			},
		}}
		err := inspectExtensions(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect extensions") {
			t.Fatalf("inspectExtensions() error = %v", err)
		}
	})
	t.Run("rows error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogExtensionsQuery: {rows: &fakeRows{err: errors.New("rows failed")}},
		}}
		err := inspectExtensions(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect extensions") {
			t.Fatalf("inspectExtensions() error = %v", err)
		}
	})
	t.Run("unknown schema", func(t *testing.T) {
		err := applyCatalogExtensions(expectedCatalogModel(), []catalogExtensionRow{{
			Schema: "missing", Name: "postgis", Version: "3.5.0",
		}})
		if err == nil || !strings.Contains(err.Error(), "unknown schema") {
			t.Fatalf("applyCatalogExtensions() error = %v", err)
		}
	})
	t.Run("catalog integration error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogExtensionsQuery: {err: errors.New("extension query failed")},
		}}
		var database schema.Database
		err := inspectCatalog(context.Background(), session, &database)
		if err == nil || !strings.Contains(err.Error(), "inspect extensions") {
			t.Fatalf("inspectCatalog() error = %v", err)
		}
	})
}

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type fakeRows struct {
	pgx.Rows
	rows    [][]any
	index   int
	scanErr error
	err     error
	closed  bool
}

func (f *fakeRows) Close() {
	f.closed = true
}

func (f *fakeRows) Err() error {
	return f.err
}

func (f *fakeRows) Next() bool {
	if f.index >= len(f.rows) {
		return false
	}
	f.index++
	return true
}

func (f *fakeRows) Scan(dest ...any) error {
	if f.scanErr != nil {
		return f.scanErr
	}
	values := f.rows[f.index-1]
	if len(dest) != len(values) {
		return fmt.Errorf("scan width %d != %d", len(dest), len(values))
	}
	for index, target := range dest {
		switch typed := target.(type) {
		case *string:
			value, ok := values[index].(string)
			if !ok {
				return fmt.Errorf("value %d is %T, want string", index, values[index])
			}
			*typed = value
		case *bool:
			value, ok := values[index].(bool)
			if !ok {
				return fmt.Errorf("value %d is %T, want bool", index, values[index])
			}
			*typed = value
		case *pgtype.Int8:
			if values[index] == nil {
				*typed = pgtype.Int8{}
				continue
			}
			value, ok := values[index].(int64)
			if !ok {
				return fmt.Errorf("value %d is %T, want int64", index, values[index])
			}
			*typed = pgtype.Int8{Int64: value, Valid: true}
		case *[]string:
			value, ok := values[index].([]string)
			if !ok {
				return fmt.Errorf("value %d is %T, want []string", index, values[index])
			}
			*typed = append([]string(nil), value...)
		case *int64:
			value, ok := values[index].(int64)
			if !ok {
				return fmt.Errorf("value %d is %T, want int64", index, values[index])
			}
			*typed = value
		default:
			return fmt.Errorf("unsupported destination %T", target)
		}
	}
	return nil
}

type fakeCatalogResult struct {
	rows *fakeRows
	err  error
}

type fakeCatalogSession struct {
	responses map[string]fakeCatalogResult
	queries   []string
}

func (s *fakeCatalogSession) Query(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
	s.queries = append(s.queries, query)
	result, ok := s.responses[query]
	if !ok {
		return &fakeRows{}, nil
	}
	if result.err != nil {
		return nil, result.err
	}
	if result.rows == nil {
		return &fakeRows{}, nil
	}
	return result.rows, nil
}

func (s *fakeCatalogSession) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

type catalogFixture struct {
	Schemas []struct {
		Name    string `json:"name"`
		Comment string `json:"comment"`
	} `json:"schemas"`
	Tables []struct {
		Schema  string `json:"schema"`
		Name    string `json:"name"`
		Comment string `json:"comment"`
	} `json:"tables"`
	Columns []struct {
		Schema            string `json:"schema"`
		Table             string `json:"table"`
		Name              string `json:"name"`
		Type              string `json:"type"`
		Nullable          bool   `json:"nullable"`
		Default           string `json:"default"`
		Identity          string `json:"identity"`
		IdentityStart     *int64 `json:"identity_start"`
		IdentityIncrement *int64 `json:"identity_increment"`
		Serial            bool   `json:"serial"`
		Comment           string `json:"comment"`
	} `json:"columns"`
}

func loadCatalogFixture(t *testing.T) catalogFixture {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "catalog", "core.json"))
	if err != nil {
		t.Fatalf("read catalog fixture: %v", err)
	}
	var fixture catalogFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode catalog fixture: %v", err)
	}
	return fixture
}

func nullableAny(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func fixtureCatalogSession(fixture catalogFixture) *fakeCatalogSession {
	schemaRows := make([][]any, 0, len(fixture.Schemas))
	for _, row := range fixture.Schemas {
		schemaRows = append(schemaRows, []any{row.Name, row.Comment})
	}
	tableRows := make([][]any, 0, len(fixture.Tables))
	for _, row := range fixture.Tables {
		tableRows = append(tableRows, []any{row.Schema, row.Name, row.Comment})
	}
	columnRows := make([][]any, 0, len(fixture.Columns))
	for _, row := range fixture.Columns {
		columnRows = append(columnRows, []any{
			row.Schema, row.Table, row.Name, row.Type, row.Nullable, row.Default,
			row.Identity, nullableAny(row.IdentityStart), nullableAny(row.IdentityIncrement),
			row.Serial, row.Comment,
		})
	}
	return &fakeCatalogSession{responses: map[string]fakeCatalogResult{
		catalogSchemasQuery: {rows: &fakeRows{rows: schemaRows}},
		catalogTablesQuery:  {rows: &fakeRows{rows: tableRows}},
		catalogColumnsQuery: {rows: &fakeRows{rows: columnRows}},
	}}
}

func catalogInt64(value int64) *int64 {
	return &value
}

func expectedCatalogModel() []relational.Schema {
	return []relational.Schema{
		{
			Name: "app",
			Tables: []relational.Table{{
				Schema: "app",
				Name:   "accounts",
				Columns: []relational.Column{
					{Name: "id", Type: relational.TypeRef{Name: "bigint"}, Nullable: false},
				},
			}},
		},
		{Name: "empty", Comment: "Empty schema"},
		{
			Name:    "public",
			Comment: `Public "schema"`,
			Tables: []relational.Table{{
				Schema:  "public",
				Name:    "users",
				Comment: "Application users",
				Columns: []relational.Column{
					{
						Name: "id", Type: relational.TypeRef{Name: "bigint"}, Nullable: false,
						Identity: &relational.Identity{Kind: relational.IdentityAlways},
						Comment:  `Primary "identifier"`,
					},
					{
						Name: "legacy_id", Type: relational.TypeRef{Name: "integer"},
						Nullable: true, Serial: relational.SerialNormal,
					},
					{
						Name: "small_code", Type: relational.TypeRef{Name: "smallint"},
						Nullable: true, Serial: relational.SerialSmall,
					},
					{
						Name: "big_code", Type: relational.TypeRef{Name: "bigint"},
						Nullable: true, Serial: relational.SerialBig,
					},
					{
						Name:     "email",
						Type:     relational.TypeRef{Name: "character varying", Modifiers: []string{"255"}},
						Nullable: false, Comment: "Email",
					},
					{
						Name: "location",
						Type: relational.TypeRef{
							Name: "geometry", Modifiers: []string{"Point", "4326"}, ArrayDimensions: 1,
						},
						Nullable: true,
					},
					{
						Name: "nextval_manual", Type: relational.TypeRef{Name: "integer"},
						Nullable: true, Default: "nextval('public.other_seq'::regclass)",
					},
					{
						Name: "custom_identity", Type: relational.TypeRef{Name: "bigint"},
						Nullable: false,
						Identity: &relational.Identity{
							Kind:  relational.IdentityByDefault,
							Start: catalogInt64(100), Increment: catalogInt64(5),
						},
					},
					{
						Name: "partial_identity", Type: relational.TypeRef{Name: "integer"},
						Nullable: false,
						Identity: &relational.Identity{
							Kind: relational.IdentityAlways, Increment: catalogInt64(2),
						},
					},
				},
			}},
		},
	}
}

func TestInspectCoreCatalogFixture(t *testing.T) {
	fixture := loadCatalogFixture(t)
	session := fixtureCatalogSession(fixture)
	schemas, err := inspectCoreCatalog(context.Background(), session)
	if err != nil {
		t.Fatalf("inspectCoreCatalog() error = %v", err)
	}
	if !reflect.DeepEqual(schemas, expectedCatalogModel()) {
		t.Fatalf("inspectCoreCatalog() = %#v\nwant %#v", schemas, expectedCatalogModel())
	}
	if len(session.queries) != 3 {
		t.Fatalf("queries = %d, want 3", len(session.queries))
	}
}

func TestInspectCoreCatalogQueryErrors(t *testing.T) {
	failing := errors.New("catalog failure")
	scanFailure := func() fakeCatalogResult {
		return fakeCatalogResult{rows: &fakeRows{rows: [][]any{{"public"}}, scanErr: failing}}
	}
	rowFailure := func() fakeCatalogResult {
		return fakeCatalogResult{rows: &fakeRows{err: failing}}
	}
	cases := []struct {
		name   string
		query  string
		result fakeCatalogResult
		want   string
	}{
		{name: "schema query", query: catalogSchemasQuery, result: fakeCatalogResult{err: failing}, want: "inspect schemas"},
		{name: "table query", query: catalogTablesQuery, result: fakeCatalogResult{err: failing}, want: "inspect tables"},
		{name: "column query", query: catalogColumnsQuery, result: fakeCatalogResult{err: failing}, want: "inspect columns"},
		{name: "schema scan", query: catalogSchemasQuery, result: scanFailure(), want: "inspect schemas"},
		{name: "table scan", query: catalogTablesQuery, result: scanFailure(), want: "inspect tables"},
		{name: "column scan", query: catalogColumnsQuery, result: scanFailure(), want: "inspect columns"},
		{name: "schema rows", query: catalogSchemasQuery, result: rowFailure(), want: "inspect schemas"},
		{name: "table rows", query: catalogTablesQuery, result: rowFailure(), want: "inspect tables"},
		{name: "column rows", query: catalogColumnsQuery, result: rowFailure(), want: "inspect columns"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
				testCase.query: testCase.result,
			}}
			schemas, err := inspectCoreCatalog(context.Background(), session)
			if err == nil || !strings.Contains(err.Error(), testCase.want) ||
				!errors.Is(err, failing) {
				t.Fatalf("inspectCoreCatalog() = %#v, %v; want %q wrapping failure", schemas, err, testCase.want)
			}
		})
	}
}

func TestBuildCatalogModelErrors(t *testing.T) {
	baseSchemas := []catalogSchemaRow{{Name: "public"}}
	baseTables := []catalogTableRow{{Schema: "public", Name: "users"}}
	column := func(mutate func(*catalogColumnRow)) []catalogColumnRow {
		row := catalogColumnRow{Schema: "public", Table: "users", Name: "id", Type: "integer"}
		mutate(&row)
		return []catalogColumnRow{row}
	}
	cases := []struct {
		name     string
		schemas  []catalogSchemaRow
		tables   []catalogTableRow
		columns  []catalogColumnRow
		wantText string
	}{
		{
			name:     "duplicate schema",
			schemas:  []catalogSchemaRow{{Name: "public"}, {Name: "public"}},
			wantText: "duplicate schema",
		},
		{
			name:    "unknown table schema",
			schemas: baseSchemas, tables: []catalogTableRow{{Schema: "missing", Name: "users"}},
			wantText: "unknown schema",
		},
		{
			name:     "duplicate table",
			schemas:  baseSchemas,
			tables:   []catalogTableRow{{Schema: "public", Name: "users"}, {Schema: "public", Name: "users"}},
			wantText: "duplicate table",
		},
		{
			name:    "unknown column schema",
			schemas: baseSchemas, tables: baseTables,
			columns:  column(func(row *catalogColumnRow) { row.Schema = "missing" }),
			wantText: "unknown schema",
		},
		{
			name:    "unknown column table",
			schemas: baseSchemas, tables: baseTables,
			columns:  column(func(row *catalogColumnRow) { row.Table = "missing" }),
			wantText: "unknown table",
		},
		{
			name:    "invalid type",
			schemas: baseSchemas, tables: baseTables,
			columns:  column(func(row *catalogColumnRow) { row.Type = "integer[3]" }),
			wantText: "invalid PostgreSQL type",
		},
		{
			name:    "identity kind",
			schemas: baseSchemas, tables: baseTables,
			columns:  column(func(row *catalogColumnRow) { row.IdentityKind = "x" }),
			wantText: "unsupported identity kind",
		},
		{
			name:    "serial text",
			schemas: baseSchemas, tables: baseTables,
			columns: column(func(row *catalogColumnRow) {
				row.Type = "text"
				row.Serial = true
			}),
			wantText: "unsupported type",
		},
		{
			name:    "serial array",
			schemas: baseSchemas, tables: baseTables,
			columns: column(func(row *catalogColumnRow) {
				row.Type = "integer[]"
				row.Serial = true
			}),
			wantText: "unsupported type",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			model, err := buildCatalogModel(testCase.schemas, testCase.tables, testCase.columns)
			if model != nil || err == nil || !strings.Contains(err.Error(), testCase.wantText) {
				t.Fatalf("buildCatalogModel() = %#v, %v; want nil and %q", model, err, testCase.wantText)
			}
		})
	}
}

func TestInspectCatalogPopulatesDatabase(t *testing.T) {
	fixture := loadCatalogFixture(t)
	var database schema.Database
	err := inspectCatalog(context.Background(), fixtureCatalogSession(fixture), &database)
	if err != nil {
		t.Fatalf("inspectCatalog() error = %v", err)
	}
	expected := expectedCatalogModel()
	if len(database.Schemas) != len(expected) {
		t.Fatalf("database schemas = %d, want %d", len(database.Schemas), len(expected))
	}
	for index, raw := range database.Schemas {
		object, ok := raw.(Object)
		if !ok {
			t.Fatalf("schema object %d is %T", index, raw)
		}
		value, ok := object.Value.(relational.Schema)
		if !ok || !reflect.DeepEqual(value, expected[index]) {
			t.Fatalf("schema object %d = %#v, want %#v", index, object.Value, expected[index])
		}
	}
}

func TestInspectCatalogSchemaErrors(t *testing.T) {
	t.Run("catalog query error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogSchemasQuery: {err: errors.New("catalog query failed")},
		}}
		var database schema.Database
		err := inspectCatalog(context.Background(), session, &database)
		if err == nil || !strings.Contains(err.Error(), "inspect schemas") {
			t.Fatalf("inspectCatalog() error = %v", err)
		}
	})
	t.Run("invalid schema name", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogSchemasQuery: {rows: &fakeRows{rows: [][]any{{"", ""}}}},
		}}
		var database schema.Database
		err := inspectCatalog(context.Background(), session, &database)
		if err == nil || !strings.Contains(err.Error(), "inspect schema") {
			t.Fatalf("inspectCatalog() error = %v", err)
		}
	})
	t.Run("duplicate database schema", func(t *testing.T) {
		address, err := schema.NewAddress("schema", "app")
		if err != nil {
			t.Fatalf("NewAddress() error = %v", err)
		}
		database := schema.Database{Schemas: []schema.Object{
			newObject(address, relational.Schema{Name: "app"}, hcl.Range{}),
		}}
		fixture := loadCatalogFixture(t)
		err = inspectCatalog(context.Background(), fixtureCatalogSession(fixture), &database)
		if err == nil || !strings.Contains(err.Error(), "inspect schema") {
			t.Fatalf("inspectCatalog() error = %v", err)
		}
	})
}

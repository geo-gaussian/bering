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

type indexFixtureRow struct {
	Schema           string   `json:"schema"`
	Table            string   `json:"table"`
	Name             string   `json:"name"`
	Unique           bool     `json:"unique"`
	Method           string   `json:"method"`
	EntryColumns     []string `json:"entry_columns"`
	EntryExpressions []string `json:"entry_expressions"`
	EntryOpClasses   []string `json:"entry_opclasses"`
	EntryOrders      []string `json:"entry_orders"`
	EntryNulls       []string `json:"entry_nulls"`
	Include          []string `json:"include"`
	Predicate        string   `json:"predicate"`
	Comment          string   `json:"comment"`
}

func loadIndexFixture(t *testing.T) []catalogIndexRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "catalog", "indexes.json"))
	if err != nil {
		t.Fatalf("read indexes fixture: %v", err)
	}
	var fixture []indexFixtureRow
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode indexes fixture: %v", err)
	}
	rows := make([]catalogIndexRow, len(fixture))
	for index, row := range fixture {
		rows[index] = catalogIndexRow{
			Schema: row.Schema, Table: row.Table, Name: row.Name, Unique: row.Unique,
			Method: row.Method, EntryColumns: row.EntryColumns,
			EntryExpressions: row.EntryExpressions, EntryOpClasses: row.EntryOpClasses,
			EntryOrders: row.EntryOrders, EntryNulls: row.EntryNulls, Include: row.Include,
			Predicate: row.Predicate, Comment: row.Comment,
		}
	}
	return rows
}

func indexFixtureSession(rows []catalogIndexRow) *fakeCatalogSession {
	fixtureRows := make([][]any, len(rows))
	for index, row := range rows {
		fixtureRows[index] = []any{
			row.Schema, row.Table, row.Name, row.Unique, row.Method,
			row.EntryColumns, row.EntryExpressions, row.EntryOpClasses,
			row.EntryOrders, row.EntryNulls, row.Include, row.Predicate, row.Comment,
		}
	}
	return &fakeCatalogSession{responses: map[string]fakeCatalogResult{
		catalogIndexesQuery: {rows: &fakeRows{rows: fixtureRows}},
	}}
}

func TestInspectIndexesFixture(t *testing.T) {
	rows := loadIndexFixture(t)
	schemas := expectedCatalogModel()
	if err := inspectIndexes(context.Background(), indexFixtureSession(rows), schemas); err != nil {
		t.Fatalf("inspectIndexes() error = %v", err)
	}
	users := schemas[2].Tables[0]
	want := []relational.Index{
		{
			Name: "users_email_idx", Unique: true, Method: "btree",
			Entries: []relational.IndexEntry{
				{
					Column: "email", OpClass: "text_ops",
					Order: relational.IndexOrderDesc, Nulls: relational.NullsLast,
				},
				{
					Expression: "lower(email)", OpClass: "text_ops",
					Order: relational.IndexOrderAsc, Nulls: relational.NullsLast,
				},
			},
			Include: []string{"id", "email"}, Predicate: "email is not null",
			Comment: `Email "lookup"`,
		},
		{
			Name: "users_label_gin", Method: "gin",
			Entries: []relational.IndexEntry{{
				Expression: "lower(label)", OpClass: "text_ops",
				Order: relational.IndexOrderAsc, Nulls: relational.NullsLast,
			}},
		},
		{
			Name: "users_legacy_idx", Method: "btree",
			Entries: []relational.IndexEntry{{
				Column: "legacy_id", OpClass: "int4_ops",
				Order: relational.IndexOrderAsc, Nulls: relational.NullsLast,
			}},
		},
	}
	if !reflect.DeepEqual(users.Indexes, want) {
		t.Fatalf("users indexes = %#v\nwant %#v", users.Indexes, want)
	}
}

func TestInspectIndexesErrors(t *testing.T) {
	t.Run("query error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogIndexesQuery: {err: errors.New("index query failed")},
		}}
		err := inspectIndexes(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect indexes") {
			t.Fatalf("inspectIndexes() error = %v", err)
		}
	})
	t.Run("scan error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogIndexesQuery: {
				rows: &fakeRows{rows: [][]any{{"public"}}, scanErr: errors.New("scan failed")},
			},
		}}
		err := inspectIndexes(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect indexes") {
			t.Fatalf("inspectIndexes() error = %v", err)
		}
	})
	t.Run("rows error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogIndexesQuery: {rows: &fakeRows{err: errors.New("rows failed")}},
		}}
		err := inspectIndexes(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect indexes") {
			t.Fatalf("inspectIndexes() error = %v", err)
		}
	})
	t.Run("catalog integration error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogIndexesQuery: {err: errors.New("index query failed")},
		}}
		var database schema.Database
		err := inspectCatalog(context.Background(), session, &database)
		if err == nil || !strings.Contains(err.Error(), "inspect indexes") {
			t.Fatalf("inspectCatalog() error = %v", err)
		}
	})
}

func TestApplyCatalogIndexesErrors(t *testing.T) {
	validEntry := func() catalogIndexRow {
		return catalogIndexRow{
			Schema: "public", Table: "users", Name: "users_idx", Method: "btree",
			EntryColumns: []string{"id"}, EntryExpressions: []string{""},
			EntryOpClasses: []string{"int4_ops"}, EntryOrders: []string{"asc"},
			EntryNulls: []string{"last"},
		}
	}
	cases := []struct {
		name string
		row  catalogIndexRow
		want string
	}{
		{
			name: "unknown table",
			row: func() catalogIndexRow {
				row := validEntry()
				row.Table = "missing"
				return row
			}(),
			want: "unknown table",
		},
		{
			name: "empty entries",
			row: func() catalogIndexRow {
				row := validEntry()
				row.EntryColumns = nil
				row.EntryExpressions = nil
				row.EntryOpClasses = nil
				row.EntryOrders = nil
				row.EntryNulls = nil
				return row
			}(),
			want: "invalid index entry metadata",
		},
		{
			name: "mismatched metadata",
			row: func() catalogIndexRow {
				row := validEntry()
				row.EntryExpressions = nil
				return row
			}(),
			want: "invalid index entry metadata",
		},
		{
			name: "both column and expression",
			row: func() catalogIndexRow {
				row := validEntry()
				row.EntryExpressions = []string{"lower(id)"}
				return row
			}(),
			want: "exactly one of column or expression",
		},
		{
			name: "neither column nor expression",
			row: func() catalogIndexRow {
				row := validEntry()
				row.EntryColumns = []string{""}
				return row
			}(),
			want: "exactly one of column or expression",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := applyCatalogIndexes(expectedCatalogModel(), []catalogIndexRow{testCase.row})
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("applyCatalogIndexes() error = %v, want %q", err, testCase.want)
			}
		})
	}
}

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

type constraintFixtureRow struct {
	Schema     string   `json:"schema"`
	Table      string   `json:"table"`
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Columns    []string `json:"columns"`
	RefSchema  string   `json:"ref_schema"`
	RefTable   string   `json:"ref_table"`
	RefColumns []string `json:"ref_columns"`
	OnDelete   string   `json:"on_delete"`
	OnUpdate   string   `json:"on_update"`
	Match      string   `json:"match"`
	Expression string   `json:"expression"`
}

func loadConstraintFixture(t *testing.T) []catalogConstraintRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "catalog", "constraints.json"))
	if err != nil {
		t.Fatalf("read constraints fixture: %v", err)
	}
	var fixture []constraintFixtureRow
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode constraints fixture: %v", err)
	}
	rows := make([]catalogConstraintRow, len(fixture))
	for index, row := range fixture {
		rows[index] = catalogConstraintRow{
			Schema: row.Schema, Table: row.Table, Name: row.Name, Kind: row.Kind,
			Columns: row.Columns, RefSchema: row.RefSchema, RefTable: row.RefTable,
			RefColumns: row.RefColumns, OnDelete: row.OnDelete, OnUpdate: row.OnUpdate,
			Match: row.Match, Expression: row.Expression,
		}
	}
	return rows
}

func constraintFixtureSession(rows []catalogConstraintRow) *fakeCatalogSession {
	fixtureRows := make([][]any, len(rows))
	for index, row := range rows {
		fixtureRows[index] = []any{
			row.Schema, row.Table, row.Name, row.Kind, row.Columns,
			row.RefSchema, row.RefTable, row.RefColumns, row.OnDelete,
			row.OnUpdate, row.Match, row.Expression,
		}
	}
	return &fakeCatalogSession{responses: map[string]fakeCatalogResult{
		catalogConstraintsQuery: {rows: &fakeRows{rows: fixtureRows}},
	}}
}

func TestInspectConstraintsFixture(t *testing.T) {
	rows := loadConstraintFixture(t)
	schemas := expectedCatalogModel()
	if err := inspectConstraints(context.Background(), constraintFixtureSession(rows), schemas); err != nil {
		t.Fatalf("inspectConstraints() error = %v", err)
	}
	accounts := schemas[0].Tables[0]
	if !reflect.DeepEqual(accounts.PrimaryKey, &relational.PrimaryKey{
		Name: "accounts_pkey", Columns: []string{"id"},
	}) {
		t.Fatalf("accounts primary key = %#v", accounts.PrimaryKey)
	}
	users := schemas[2].Tables[0]
	if !reflect.DeepEqual(users.PrimaryKey, &relational.PrimaryKey{
		Name: "users_pkey", Columns: []string{"id"},
	}) {
		t.Fatalf("users primary key = %#v", users.PrimaryKey)
	}
	if len(users.UniqueConstraints) != 2 ||
		users.UniqueConstraints[0].Name != "email_unique" ||
		users.UniqueConstraints[1].Name != "z_extra_unique" {
		t.Fatalf("unique constraints = %#v", users.UniqueConstraints)
	}
	if len(users.ForeignKeys) != 2 || len(users.Checks) != 2 {
		t.Fatalf("foreign keys=%#v checks=%#v", users.ForeignKeys, users.Checks)
	}
	if !reflect.DeepEqual(users.ForeignKeys[0], relational.ForeignKey{
		Name: "account_fk", Schema: "app", Table: "accounts",
		Columns: []string{"legacy_id"}, RefColumns: []string{"id"},
		OnDelete: relational.Cascade, OnUpdate: relational.SetNull, Match: "full",
	}) {
		t.Fatalf("account foreign key = %#v", users.ForeignKeys[0])
	}
	if !reflect.DeepEqual(users.ForeignKeys[1], relational.ForeignKey{
		Name: "manager_fk", Schema: "public", Table: "users",
		Columns: []string{"legacy_id"}, RefColumns: []string{"id"},
		OnDelete: relational.NoAction, OnUpdate: relational.NoAction, Match: "simple",
	}) {
		t.Fatalf("manager foreign key = %#v", users.ForeignKeys[1])
	}
	if users.Checks[0].Name != "email_present" || users.Checks[0].Expression != "length(email) > 0" ||
		users.Checks[1].Name != "id_positive" || users.Checks[1].Expression != "id > 0" {
		t.Fatalf("checks = %#v", users.Checks)
	}
}

func TestInspectConstraintsErrors(t *testing.T) {
	t.Run("query error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogConstraintsQuery: {err: errors.New("constraint query failed")},
		}}
		err := inspectConstraints(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect constraints") {
			t.Fatalf("inspectConstraints() error = %v", err)
		}
	})
	t.Run("scan error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogConstraintsQuery: {
				rows: &fakeRows{rows: [][]any{{"public"}}, scanErr: errors.New("scan failed")},
			},
		}}
		err := inspectConstraints(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect constraints") {
			t.Fatalf("inspectConstraints() error = %v", err)
		}
	})
	t.Run("rows error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogConstraintsQuery: {rows: &fakeRows{err: errors.New("rows failed")}},
		}}
		err := inspectConstraints(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect constraints") {
			t.Fatalf("inspectConstraints() error = %v", err)
		}
	})
	t.Run("catalog integration error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogConstraintsQuery: {err: errors.New("constraint query failed")},
		}}
		var database schema.Database
		err := inspectCatalog(context.Background(), session, &database)
		if err == nil || !strings.Contains(err.Error(), "inspect constraints") {
			t.Fatalf("inspectCatalog() error = %v", err)
		}
	})
}

func TestApplyCatalogConstraintsErrors(t *testing.T) {
	keyRow := func(mutate func(*catalogConstraintRow)) []catalogConstraintRow {
		row := catalogConstraintRow{
			Schema: "public", Table: "users", Name: "constraint", Kind: "u",
			Columns: []string{"id"},
		}
		mutate(&row)
		return []catalogConstraintRow{row}
	}
	cases := []struct {
		name string
		rows []catalogConstraintRow
		want string
	}{
		{
			name: "unknown table",
			rows: keyRow(func(row *catalogConstraintRow) { row.Table = "missing" }),
			want: "unknown table",
		},
		{
			name: "duplicate primary key",
			rows: []catalogConstraintRow{
				{Schema: "public", Table: "users", Name: "one", Kind: "p", Columns: []string{"id"}},
				{Schema: "public", Table: "users", Name: "two", Kind: "p", Columns: []string{"id"}},
			},
			want: "multiple primary keys",
		},
		{
			name: "delete action",
			rows: keyRow(func(row *catalogConstraintRow) {
				row.Kind = "f"
				row.OnDelete = "x"
			}),
			want: "unsupported reference action",
		},
		{
			name: "update action",
			rows: keyRow(func(row *catalogConstraintRow) {
				row.Kind = "f"
				row.OnDelete = "a"
				row.OnUpdate = "x"
			}),
			want: "unsupported reference action",
		},
		{
			name: "match type",
			rows: keyRow(func(row *catalogConstraintRow) {
				row.Kind = "f"
				row.OnDelete = "a"
				row.OnUpdate = "a"
				row.Match = "x"
			}),
			want: "unsupported match type",
		},
		{
			name: "unsupported kind",
			rows: keyRow(func(row *catalogConstraintRow) { row.Kind = "x" }),
			want: "unsupported kind",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := applyCatalogConstraints(expectedCatalogModel(), testCase.rows)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("applyCatalogConstraints() error = %v, want %q", err, testCase.want)
			}
		})
	}
}

func TestPostgresConstraintCodeMappings(t *testing.T) {
	actions := map[string]relational.ReferenceAction{
		"a": relational.NoAction, "r": relational.Restrict, "c": relational.Cascade,
		"n": relational.SetNull, "d": relational.SetDefault,
	}
	for code, want := range actions {
		got, err := postgresReferenceAction(code)
		if err != nil || got != want {
			t.Fatalf("postgresReferenceAction(%q) = %q, %v; want %q", code, got, err, want)
		}
	}
	matches := map[string]string{"f": "full", "p": "partial", "s": "simple"}
	for code, want := range matches {
		got, err := postgresMatchType(code)
		if err != nil || got != want {
			t.Fatalf("postgresMatchType(%q) = %q, %v; want %q", code, got, err, want)
		}
	}
}

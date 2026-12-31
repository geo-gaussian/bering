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

type sequenceFixtureRow struct {
	Schema      string `json:"schema"`
	Name        string `json:"name"`
	Comment     string `json:"comment"`
	DataType    string `json:"data_type"`
	Start       int64  `json:"start"`
	Increment   int64  `json:"increment"`
	MinValue    int64  `json:"min_value"`
	MaxValue    int64  `json:"max_value"`
	Cache       int64  `json:"cache"`
	Cycle       bool   `json:"cycle"`
	OwnerSchema string `json:"owner_schema"`
	OwnerTable  string `json:"owner_table"`
	OwnerColumn string `json:"owner_column"`
}

func loadSequenceFixture(t *testing.T) []catalogSequenceRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "catalog", "sequences.json"))
	if err != nil {
		t.Fatalf("read sequences fixture: %v", err)
	}
	var fixture []sequenceFixtureRow
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode sequences fixture: %v", err)
	}
	rows := make([]catalogSequenceRow, len(fixture))
	for index, row := range fixture {
		rows[index] = catalogSequenceRow{
			Schema: row.Schema, Name: row.Name, Comment: row.Comment, DataType: row.DataType,
			Start: row.Start, Increment: row.Increment, MinValue: row.MinValue,
			MaxValue: row.MaxValue, Cache: row.Cache, Cycle: row.Cycle,
			OwnerSchema: row.OwnerSchema, OwnerTable: row.OwnerTable, OwnerColumn: row.OwnerColumn,
		}
	}
	return rows
}

func sequenceFixtureSession(rows []catalogSequenceRow) *fakeCatalogSession {
	fixtureRows := make([][]any, len(rows))
	for index, row := range rows {
		fixtureRows[index] = []any{
			row.Schema, row.Name, row.Comment, row.DataType, row.Start, row.Increment,
			row.MinValue, row.MaxValue, row.Cache, row.Cycle,
			row.OwnerSchema, row.OwnerTable, row.OwnerColumn,
		}
	}
	return &fakeCatalogSession{responses: map[string]fakeCatalogResult{
		catalogSequencesQuery: {rows: &fakeRows{rows: fixtureRows}},
	}}
}

func TestInspectSequencesFixture(t *testing.T) {
	rows := loadSequenceFixture(t)
	schemas := expectedCatalogModel()
	if err := inspectSequences(context.Background(), sequenceFixtureSession(rows), schemas); err != nil {
		t.Fatalf("inspectSequences() error = %v", err)
	}
	wantApp := []relational.Sequence{
		{
			Schema: "app", Name: "accounts_id_seq", DataType: "bigint",
			Start: int64Pointer(1), Increment: int64Pointer(1), MinValue: int64Pointer(1),
			MaxValue: int64Pointer(9223372036854775807), Cache: int64Pointer(1),
			OwnedBy: &relational.SequenceOwner{Schema: "app", Table: "accounts", Column: "id"},
		},
		{
			Schema: "app", Name: "minimal_seq", DataType: "bigint",
			Start: int64Pointer(1), Increment: int64Pointer(1), MinValue: int64Pointer(1),
			MaxValue: int64Pointer(9223372036854775807), Cache: int64Pointer(1),
		},
	}
	if !reflect.DeepEqual(schemas[0].Sequences, wantApp) {
		t.Fatalf("app sequences = %#v\nwant %#v", schemas[0].Sequences, wantApp)
	}
	wantPublic := []relational.Sequence{
		{
			Schema: "public", Name: "cycle_seq", Comment: "Cyclic sequence", DataType: "integer",
			Start: int64Pointer(10), Increment: int64Pointer(5), MinValue: int64Pointer(10),
			MaxValue: int64Pointer(100), Cache: int64Pointer(2), Cycle: true,
		},
		{
			Schema: "public", Name: "users_email_seq", Comment: "Email sequence",
			DataType: "bigint", Start: int64Pointer(1), Increment: int64Pointer(1),
			MinValue: int64Pointer(1), MaxValue: int64Pointer(9223372036854775807),
			Cache:   int64Pointer(1),
			OwnedBy: &relational.SequenceOwner{Schema: "public", Table: "users", Column: "email"},
		},
	}
	if !reflect.DeepEqual(schemas[2].Sequences, wantPublic) {
		t.Fatalf("public sequences = %#v\nwant %#v", schemas[2].Sequences, wantPublic)
	}
}

func TestInspectSequencesErrors(t *testing.T) {
	baseRow := func() catalogSequenceRow {
		return catalogSequenceRow{
			Schema: "app", Name: "seq", DataType: "bigint",
			Start: 1, Increment: 1, MinValue: 1, MaxValue: 10, Cache: 1,
		}
	}
	t.Run("query error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogSequencesQuery: {err: errors.New("sequence query failed")},
		}}
		err := inspectSequences(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect sequences") {
			t.Fatalf("inspectSequences() error = %v", err)
		}
	})
	t.Run("scan error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogSequencesQuery: {
				rows: &fakeRows{rows: [][]any{{"public"}}, scanErr: errors.New("scan failed")},
			},
		}}
		err := inspectSequences(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect sequences") {
			t.Fatalf("inspectSequences() error = %v", err)
		}
	})
	t.Run("rows error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogSequencesQuery: {rows: &fakeRows{err: errors.New("rows failed")}},
		}}
		err := inspectSequences(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect sequences") {
			t.Fatalf("inspectSequences() error = %v", err)
		}
	})
	t.Run("catalog integration error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogSequencesQuery: {err: errors.New("sequence query failed")},
		}}
		var database schema.Database
		err := inspectCatalog(context.Background(), session, &database)
		if err == nil || !strings.Contains(err.Error(), "inspect sequences") {
			t.Fatalf("inspectCatalog() error = %v", err)
		}
	})
	cases := []struct {
		name string
		row  catalogSequenceRow
		want string
	}{
		{
			name: "unknown schema",
			row: func() catalogSequenceRow {
				row := baseRow()
				row.Schema = "missing"
				return row
			}(),
			want: "unknown schema",
		},
		{
			name: "unknown owner table",
			row: func() catalogSequenceRow {
				row := baseRow()
				row.OwnerSchema = "public"
				row.OwnerTable = "missing"
				row.OwnerColumn = "id"
				return row
			}(),
			want: "unknown owned_by table",
		},
		{
			name: "unknown owner column",
			row: func() catalogSequenceRow {
				row := baseRow()
				row.OwnerSchema = "public"
				row.OwnerTable = "users"
				row.OwnerColumn = "missing"
				return row
			}(),
			want: "unknown owned_by column",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := applyCatalogSequences(expectedCatalogModel(), []catalogSequenceRow{testCase.row})
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("applyCatalogSequences() error = %v, want %q", err, testCase.want)
			}
		})
	}
}

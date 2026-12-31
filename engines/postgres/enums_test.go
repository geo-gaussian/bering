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

type enumFixtureRow struct {
	Schema  string   `json:"schema"`
	Name    string   `json:"name"`
	Comment string   `json:"comment"`
	Values  []string `json:"values"`
}

func loadEnumFixture(t *testing.T) []catalogEnumRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "catalog", "enums.json"))
	if err != nil {
		t.Fatalf("read enums fixture: %v", err)
	}
	var fixture []enumFixtureRow
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode enums fixture: %v", err)
	}
	rows := make([]catalogEnumRow, len(fixture))
	for index, row := range fixture {
		rows[index] = catalogEnumRow{
			Schema: row.Schema, Name: row.Name, Comment: row.Comment, Values: row.Values,
		}
	}
	return rows
}

func enumFixtureSession(rows []catalogEnumRow) *fakeCatalogSession {
	fixtureRows := make([][]any, len(rows))
	for index, row := range rows {
		fixtureRows[index] = []any{row.Schema, row.Name, row.Comment, row.Values}
	}
	return &fakeCatalogSession{responses: map[string]fakeCatalogResult{
		catalogEnumsQuery: {rows: &fakeRows{rows: fixtureRows}},
	}}
}

func TestInspectEnumsFixture(t *testing.T) {
	rows := loadEnumFixture(t)
	schemas := expectedCatalogModel()
	if err := inspectEnums(context.Background(), enumFixtureSession(rows), schemas); err != nil {
		t.Fatalf("inspectEnums() error = %v", err)
	}
	wantApp := []relational.EnumType{{
		Schema: "app", Name: "role", Values: []string{"admin", "user"},
	}}
	if !reflect.DeepEqual(schemas[0].EnumTypes, wantApp) {
		t.Fatalf("app enums = %#v, want %#v", schemas[0].EnumTypes, wantApp)
	}
	wantPublic := []relational.EnumType{
		{Schema: "public", Name: "mood", Values: []string{"sad", "happy"}, Comment: "Mood"},
		{Schema: "public", Name: "work_status", Values: []string{"pending", "done"}},
	}
	if !reflect.DeepEqual(schemas[2].EnumTypes, wantPublic) {
		t.Fatalf("public enums = %#v, want %#v", schemas[2].EnumTypes, wantPublic)
	}
}

func TestInspectEnumsErrors(t *testing.T) {
	t.Run("query error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogEnumsQuery: {err: errors.New("enum query failed")},
		}}
		err := inspectEnums(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect enums") {
			t.Fatalf("inspectEnums() error = %v", err)
		}
	})
	t.Run("scan error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogEnumsQuery: {
				rows: &fakeRows{rows: [][]any{{"public"}}, scanErr: errors.New("scan failed")},
			},
		}}
		err := inspectEnums(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect enums") {
			t.Fatalf("inspectEnums() error = %v", err)
		}
	})
	t.Run("rows error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogEnumsQuery: {rows: &fakeRows{err: errors.New("rows failed")}},
		}}
		err := inspectEnums(context.Background(), session, expectedCatalogModel())
		if err == nil || !strings.Contains(err.Error(), "inspect enums") {
			t.Fatalf("inspectEnums() error = %v", err)
		}
	})
	t.Run("unknown schema", func(t *testing.T) {
		err := applyCatalogEnums(expectedCatalogModel(), []catalogEnumRow{{
			Schema: "missing", Name: "state", Values: []string{"on"},
		}})
		if err == nil || !strings.Contains(err.Error(), "unknown schema") {
			t.Fatalf("applyCatalogEnums() error = %v", err)
		}
	})
	t.Run("catalog integration error", func(t *testing.T) {
		session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
			catalogEnumsQuery: {err: errors.New("enum query failed")},
		}}
		var database schema.Database
		err := inspectCatalog(context.Background(), session, &database)
		if err == nil || !strings.Contains(err.Error(), "inspect enums") {
			t.Fatalf("inspectCatalog() error = %v", err)
		}
	})
}

func TestInspectCatalogIncludesConstraintsEnumsAndIndexes(t *testing.T) {
	fixture := loadCatalogFixture(t)
	session := fixtureCatalogSession(fixture)
	constraintRows := loadConstraintFixture(t)
	constraintSession := constraintFixtureSession(constraintRows)
	session.responses[catalogConstraintsQuery] = constraintSession.responses[catalogConstraintsQuery]
	enumRows := loadEnumFixture(t)
	enumSession := enumFixtureSession(enumRows)
	session.responses[catalogEnumsQuery] = enumSession.responses[catalogEnumsQuery]
	indexRows := loadIndexFixture(t)
	indexSession := indexFixtureSession(indexRows)
	session.responses[catalogIndexesQuery] = indexSession.responses[catalogIndexesQuery]
	sequenceRows := loadSequenceFixture(t)
	sequenceSession := sequenceFixtureSession(sequenceRows)
	session.responses[catalogSequencesQuery] = sequenceSession.responses[catalogSequencesQuery]
	extensionRows := loadExtensionFixture(t)
	extensionSession := extensionFixtureSession(extensionRows)
	session.responses[catalogExtensionsQuery] = extensionSession.responses[catalogExtensionsQuery]
	var database schema.Database
	if err := inspectCatalog(context.Background(), session, &database); err != nil {
		t.Fatalf("inspectCatalog() error = %v", err)
	}
	if len(database.Schemas) != 3 {
		t.Fatalf("database schemas = %d, want 3", len(database.Schemas))
	}
	publicObject := database.Schemas[2].(Object)
	publicSchema := publicObject.Value.(relational.Schema)
	if len(publicSchema.EnumTypes) != 2 || len(publicSchema.Tables) != 1 ||
		len(publicSchema.Sequences) != 2 || len(publicSchema.Extensions) != 2 {
		t.Fatalf("public schema = %#v", publicSchema)
	}
	users := publicSchema.Tables[0]
	if users.PrimaryKey == nil || len(users.ForeignKeys) != 2 ||
		len(users.UniqueConstraints) != 2 || len(users.Checks) != 2 || len(users.Indexes) != 3 {
		t.Fatalf("users constraints or indexes = %#v", users)
	}
	if len(database.Schemas[0].(Object).Value.(relational.Schema).Sequences) != 2 {
		t.Fatal("app sequences missing from inspected database")
	}
}

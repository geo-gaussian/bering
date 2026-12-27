package relational

import (
	"errors"
	"testing"
)

func validTable() Table {
	return Table{
		Schema: "public",
		Name:   "users",
		Columns: []Column{
			{Name: "id", Type: TypeRef{Name: "bigint"}, Nullable: false},
			{Name: "email", Type: TypeRef{Name: "varchar", Modifiers: []string{"255"}}, Nullable: false},
		},
		PrimaryKey: &PrimaryKey{Name: "users_primary", Columns: []string{"id"}},
		ForeignKeys: []ForeignKey{
			{
				Name:       "users_manager_fk",
				Schema:     "public",
				Table:      "users",
				Columns:    []string{"email"},
				RefColumns: []string{"email"},
				OnDelete:   Cascade,
				OnUpdate:   NoAction,
				Match:      "full",
			},
		},
		UniqueConstraints: []UniqueConstraint{{Name: "users_email_key", Columns: []string{"email"}}},
		Checks:            []CheckConstraint{{Name: "email_present", Expression: "length(email) > 0"}},
		Indexes: []Index{
			{
				Name:    "users_email_idx",
				Method:  "btree",
				Entries: []IndexEntry{{Column: "email", Order: IndexOrderAsc, Nulls: NullsFirst}},
				Include: []string{"id"},
			},
		},
		Comment: "users table",
	}
}

func validSchema() Schema {
	return Schema{
		Name:       "public",
		Comment:    "public schema",
		Tables:     []Table{validTable()},
		Sequences:  []Sequence{{Schema: "public", Name: "users_id_seq"}},
		Extensions: []Extension{{Schema: "public", Name: "postgis", Version: "3.5.0"}},
		EnumTypes:  []EnumType{{Schema: "public", Name: "status", Values: []string{"active", "disabled"}}},
	}
}

func TestTableValidateValid(t *testing.T) {
	table := validTable()
	if err := table.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	table.ForeignKeys[0].Schema = "other"
	if err := table.Validate(); err != nil {
		t.Fatalf("Validate() with cross-schema FK error = %v", err)
	}
	table.PrimaryKey.Name = ""
	if err := table.Validate(); err != nil {
		t.Fatalf("Validate() with unnamed primary key error = %v", err)
	}
}

func TestTableValidateInvalid(t *testing.T) {
	mutate := func(change func(*Table)) Table {
		table := validTable()
		change(&table)
		return table
	}
	cases := []struct {
		name  string
		table Table
	}{
		{name: "empty schema", table: mutate(func(t *Table) { t.Schema = "" })},
		{name: "empty name", table: mutate(func(t *Table) { t.Name = "" })},
		{name: "no columns", table: mutate(func(t *Table) {
			t.Columns = nil
			t.PrimaryKey = nil
			t.ForeignKeys = nil
			t.UniqueConstraints = nil
			t.Indexes = nil
		})},
		{name: "invalid column", table: mutate(func(t *Table) { t.Columns[0].Name = "" })},
		{name: "duplicate column", table: mutate(func(t *Table) { t.Columns[1].Name = "id" })},
		{name: "invalid primary key", table: mutate(func(t *Table) { t.PrimaryKey.Columns = nil })},
		{name: "unknown primary key column", table: mutate(func(t *Table) { t.PrimaryKey.Columns = []string{"missing"} })},
		{name: "duplicate primary key name", table: mutate(func(t *Table) { t.PrimaryKey.Name = "users_manager_fk" })},
		{name: "invalid foreign key", table: mutate(func(t *Table) { t.ForeignKeys[0].Name = "" })},
		{name: "foreign key unknown column", table: mutate(func(t *Table) {
			t.ForeignKeys[0].Columns = []string{"missing"}
		})},
		{name: "duplicate foreign key name", table: mutate(func(t *Table) {
			t.ForeignKeys = append(t.ForeignKeys, t.ForeignKeys[0])
		})},
		{name: "invalid unique", table: mutate(func(t *Table) { t.UniqueConstraints[0].Name = "" })},
		{name: "unique unknown column", table: mutate(func(t *Table) {
			t.UniqueConstraints[0].Columns = []string{"missing"}
		})},
		{name: "duplicate unique name", table: mutate(func(t *Table) { t.UniqueConstraints[0].Name = "users_manager_fk" })},
		{name: "invalid check", table: mutate(func(t *Table) { t.Checks[0].Expression = "" })},
		{name: "duplicate check name", table: mutate(func(t *Table) { t.Checks[0].Name = "users_manager_fk" })},
		{name: "invalid index", table: mutate(func(t *Table) { t.Indexes[0].Entries = nil })},
		{name: "duplicate index name", table: mutate(func(t *Table) { t.Indexes[0].Name = "users_manager_fk" })},
		{name: "index unknown column", table: mutate(func(t *Table) { t.Indexes[0].Entries[0].Column = "missing" })},
		{name: "index include unknown column", table: mutate(func(t *Table) { t.Indexes[0].Include = []string{"missing"} })},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.table.Validate(); !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}
}

func TestSchemaValidateValid(t *testing.T) {
	schema := validSchema()
	if err := schema.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestSchemaValidateInvalid(t *testing.T) {
	mutate := func(change func(*Schema)) Schema {
		schema := validSchema()
		change(&schema)
		return schema
	}
	cases := []struct {
		name   string
		schema Schema
	}{
		{name: "empty name", schema: mutate(func(s *Schema) { s.Name = "" })},
		{name: "table schema mismatch", schema: mutate(func(s *Schema) { s.Tables[0].Schema = "other" })},
		{name: "invalid table", schema: mutate(func(s *Schema) { s.Tables[0].Name = "" })},
		{name: "duplicate table", schema: mutate(func(s *Schema) {
			other := validTable()
			other.Indexes = nil
			s.Tables = append(s.Tables, other)
		})},
		{name: "duplicate index across tables", schema: mutate(func(s *Schema) {
			other := validTable()
			other.Name = "accounts"
			other.UniqueConstraints = nil
			s.Tables = append(s.Tables, other)
		})},
		{name: "invalid sequence", schema: mutate(func(s *Schema) { s.Sequences[0].Name = "" })},
		{name: "duplicate sequence", schema: mutate(func(s *Schema) {
			s.Sequences = append(s.Sequences, Sequence{Schema: "public", Name: "users_id_seq"})
		})},
		{name: "invalid extension", schema: mutate(func(s *Schema) { s.Extensions[0].Name = "" })},
		{name: "duplicate extension", schema: mutate(func(s *Schema) {
			s.Extensions = append(s.Extensions, Extension{Schema: "public", Name: "postgis"})
		})},
		{name: "invalid enum", schema: mutate(func(s *Schema) { s.EnumTypes[0].Values = nil })},
		{name: "duplicate enum", schema: mutate(func(s *Schema) {
			s.EnumTypes = append(s.EnumTypes, EnumType{Schema: "public", Name: "status", Values: []string{"active"}})
		})},
		{name: "foreign key unknown table", schema: mutate(func(s *Schema) { s.Tables[0].ForeignKeys[0].Table = "missing" })},
		{name: "foreign key unknown referenced column", schema: mutate(func(s *Schema) {
			s.Tables[0].ForeignKeys[0].RefColumns = []string{"missing"}
		})},
		{name: "foreign key target not unique", schema: mutate(func(s *Schema) {
			s.Tables[0].ForeignKeys[0].RefColumns = []string{"id"}
			s.Tables[0].ForeignKeys[0].Columns = []string{"id"}
			s.Tables[0].PrimaryKey = nil
			s.Tables[0].UniqueConstraints = nil
		})},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.schema.Validate(); !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}
	// Cross-schema foreign keys are not resolved against the local schema.
	cross := validSchema()
	cross.Tables[0].ForeignKeys[0].Schema = "remote"
	if err := cross.Validate(); err != nil {
		t.Fatalf("cross-schema Validate() error = %v", err)
	}
}

func TestColumnSetHelpers(t *testing.T) {
	if sameColumnSet([]string{"id"}, []string{"id", "email"}) {
		t.Fatal("sameColumnSet() true for different lengths")
	}
	if !sameColumnSet([]string{"id", "email"}, []string{"email", "id"}) {
		t.Fatal("sameColumnSet() false for same set")
	}
	if sameColumnSet([]string{"id"}, []string{"email"}) {
		t.Fatal("sameColumnSet() true for different sets")
	}
	target := validTable()
	if !targetHasUnique(target, []string{"id"}) {
		t.Fatal("targetHasUnique() primary key not found")
	}
	if !targetHasUnique(target, []string{"email"}) {
		t.Fatal("targetHasUnique() unique constraint not found")
	}
	if targetHasUnique(target, []string{"id", "email"}) {
		t.Fatal("targetHasUnique() true for unconstrained columns")
	}
}

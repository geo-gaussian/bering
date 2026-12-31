package hcl_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/geo-gaussian/bering/engines/postgres"
	"github.com/geo-gaussian/bering/pkg/engine"
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/relational"
)

func int64Value(value int64) *int64 {
	return &value
}

func readWriterFixture(t *testing.T, name string) []byte {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("testdata", "writer", name))
	if err != nil {
		t.Fatalf("read writer fixture %s: %v", name, err)
	}
	return bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n"))
}

func fullWriterModel() []relational.Schema {
	return []relational.Schema{
		{
			Name: "app",
			EnumTypes: []relational.EnumType{
				{Schema: "app", Name: "role", Values: []string{"admin", "user"}},
			},
			Sequences: []relational.Sequence{
				{Schema: "app", Name: "minimal_seq"},
			},
			Tables: []relational.Table{
				{
					Schema: "app",
					Name:   "accounts",
					Columns: []relational.Column{
						{Name: "id", Type: relational.TypeRef{Name: "bigint"}, Nullable: false},
					},
					PrimaryKey: &relational.PrimaryKey{Columns: []string{"id"}},
				},
			},
		},
		{
			Name:    "public",
			Comment: "Public \"schema\"",
			EnumTypes: []relational.EnumType{
				{Schema: "public", Name: "mood", Values: []string{"sad", "happy"}, Comment: "Mood"},
				{Schema: "public", Name: "work_status", Values: []string{"pending", "done"}},
			},
			Extensions: []relational.Extension{
				{Schema: "public", Name: "hstore"},
				{
					Schema: "public", Name: "postgis", Version: "3.5.0",
					Comment: "Spatial \"types\"",
				},
			},
			Sequences: []relational.Sequence{
				{
					Schema: "public", Name: "cross_seq", DataType: "integer",
					OwnedBy: &relational.SequenceOwner{Schema: "app", Table: "accounts", Column: "id"},
				},
				{
					Schema: "public", Name: "users_id_seq", DataType: "bigint",
					Start: int64Value(1), Increment: int64Value(1), MinValue: int64Value(1),
					MaxValue: int64Value(1000), Cache: int64Value(10), Cycle: true,
					OwnedBy: &relational.SequenceOwner{Schema: "public", Table: "users", Column: "id"},
					Comment: "User ids",
				},
			},
			Tables: []relational.Table{
				{
					Schema: "public",
					Name:   "audit",
					Columns: []relational.Column{
						{Name: "id", Type: relational.TypeRef{Name: "bigint"}, Nullable: false},
					},
					PrimaryKey: &relational.PrimaryKey{Columns: []string{"id"}},
				},
				{
					Schema:  "public",
					Name:    "users",
					Comment: "Application users",
					Columns: []relational.Column{
						{
							Name: "id", Type: relational.TypeRef{Name: "bigint"}, Nullable: false,
							Identity: &relational.Identity{
								Kind: relational.IdentityAlways, Start: int64Value(1),
								Increment: int64Value(1),
							},
							Comment: "Primary \"identity\"",
						},
						{
							Name: "legacy_id", Type: relational.TypeRef{Name: "integer"},
							Nullable: true, Serial: relational.SerialNormal,
						},
						{
							Name: "email", Type: relational.TypeRef{Name: "varchar", Modifiers: []string{"255"}},
							Nullable: false, Default: "lower(email)", Comment: "Email address",
						},
						{
							Name:     "label",
							Type:     relational.TypeRef{Name: "character varying", Modifiers: []string{"42"}},
							Nullable: true,
						},
						{
							Name:     "created_at",
							Type:     relational.TypeRef{Name: "timestamp with time zone", Modifiers: []string{"3"}},
							Nullable: true,
						},
						{
							Name: "tags", Type: relational.TypeRef{Name: "integer", ArrayDimensions: 2},
							Nullable: true,
						},
						{
							Name: "location",
							Type: relational.TypeRef{
								Schema: "public", Name: "geometry",
								Modifiers: []string{"PointZ", "4326"}, ArrayDimensions: 1,
							},
							Nullable: true,
						},
						{
							Name: "quoted_type",
							Type: relational.TypeRef{
								Schema: "\"GisSchema\"", Name: "\"MyType\"",
								Modifiers: []string{"One", "Two"}, ArrayDimensions: 2,
							},
							Nullable: true,
						},
						{
							Name: "simple", Type: relational.TypeRef{Name: "text"}, Nullable: true,
						},
						{
							Name: "status", Type: relational.TypeRef{Name: "varchar", Modifiers: []string{"32"}},
							Nullable: true,
						},
						{
							Name: "identity_min", Type: relational.TypeRef{Name: "integer"},
							Nullable: false, Identity: &relational.Identity{Kind: relational.IdentityByDefault},
						},
					},
					PrimaryKey: &relational.PrimaryKey{
						Name: "users_primary", Columns: []string{"id"},
					},
					UniqueConstraints: []relational.UniqueConstraint{
						{Name: "email_unique", Columns: []string{"email"}},
						{Name: "z_extra_unique", Columns: []string{"legacy_id", "id"}},
					},
					ForeignKeys: []relational.ForeignKey{
						{
							Name: "account_fk", Schema: "app", Table: "accounts",
							Columns: []string{"legacy_id"}, RefColumns: []string{"id"},
							OnDelete: relational.Cascade, OnUpdate: relational.SetNull, Match: "full",
						},
						{
							Name: "manager_fk", Schema: "public", Table: "users",
							Columns: []string{"legacy_id"}, RefColumns: []string{"id"},
						},
					},
					Checks: []relational.CheckConstraint{
						{Name: "email_present", Expression: "length(email) > 0"},
						{Name: "id_positive", Expression: "id > 0"},
					},
					Indexes: []relational.Index{
						{
							Name: "users_email_idx", Unique: true, Method: "btree",
							Entries: []relational.IndexEntry{
								{
									Column: "email", OpClass: "text_ops",
									Order: relational.IndexOrderDesc, Nulls: relational.NullsLast,
								},
								{Expression: "lower(email)", Order: relational.IndexOrderAsc},
							},
							Include: []string{"id", "email"}, Predicate: "email is not null",
							Comment: "Email \"lookup\"",
						},
						{
							Name: "users_label_gin", Method: "gin",
							Entries: []relational.IndexEntry{
								{Expression: "lower(label)"},
							},
							Include: []string{},
						},
						{
							Name: "users_legacy_idx",
							Entries: []relational.IndexEntry{
								{Column: "legacy_id"},
							},
							Include: []string{},
						},
					},
				},
			},
		},
	}
}

func reverseSlice[T any](values []T) []T {
	reversed := append([]T(nil), values...)
	for left, right := 0, len(reversed)-1; left < right; left, right = left+1, right-1 {
		reversed[left], reversed[right] = reversed[right], reversed[left]
	}
	return reversed
}

func unsortedWriterModel(canonical []relational.Schema) []relational.Schema {
	unsorted := make([]relational.Schema, len(canonical))
	for index, value := range canonical {
		copied := value
		copied.EnumTypes = reverseSlice(value.EnumTypes)
		copied.Extensions = reverseSlice(value.Extensions)
		copied.Sequences = reverseSlice(value.Sequences)
		copied.Tables = reverseSlice(value.Tables)
		for tableIndex := range copied.Tables {
			table := &copied.Tables[tableIndex]
			table.UniqueConstraints = reverseSlice(table.UniqueConstraints)
			table.ForeignKeys = reverseSlice(table.ForeignKeys)
			table.Checks = reverseSlice(table.Checks)
			table.Indexes = reverseSlice(table.Indexes)
		}
		unsorted[index] = copied
	}
	return reverseSlice(unsorted)
}

func decodeWrittenSchemas(t *testing.T, source []byte) []relational.Schema {
	t.Helper()
	parsed, diagnostics := beringhcl.ParseFile("canonical.hcl", source)
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile(canonical) diagnostics = %#v", diagnostics)
	}
	files := []beringhcl.ParsedFile{parsed}
	evaluated := beringhcl.Evaluate(files, nil)
	if len(evaluated.Diagnostics) != 0 {
		t.Fatalf("Evaluate(canonical) diagnostics = %#v", evaluated.Diagnostics)
	}
	registry := beringhcl.NewBlockRegistry()
	descriptor := engine.EngineDescriptor{Name: "postgres", BlockDecoders: postgres.BlockDecoders()}
	if err := registry.RegisterEngine(descriptor); err != nil {
		t.Fatalf("RegisterEngine() error = %v", err)
	}
	decoded := registry.DecodeFiles(files, evaluated)
	if len(decoded.Diagnostics) != 0 {
		t.Fatalf("DecodeFiles(canonical) diagnostics = %#v", decoded.Diagnostics)
	}
	if diagnostics := postgres.ValidateDirectory(decoded.Directory); len(diagnostics) != 0 {
		t.Fatalf("ValidateDirectory(canonical) diagnostics = %#v", diagnostics)
	}
	indexes := make(map[string]int)
	var schemas []relational.Schema
	for _, object := range decoded.Directory.Objects {
		decodedObject := object.(postgres.Object)
		switch value := decodedObject.Value.(type) {
		case relational.Schema:
			indexes[value.Name] = len(schemas)
			schemas = append(schemas, value)
		case relational.Table:
			index := indexes[value.Schema]
			schemas[index].Tables = append(schemas[index].Tables, value)
		case relational.Sequence:
			index := indexes[value.Schema]
			schemas[index].Sequences = append(schemas[index].Sequences, value)
		case relational.Extension:
			index := indexes[value.Schema]
			schemas[index].Extensions = append(schemas[index].Extensions, value)
		case relational.EnumType:
			index := indexes[value.Schema]
			schemas[index].EnumTypes = append(schemas[index].EnumTypes, value)
		default:
			t.Fatalf("unexpected decoded object %T", decodedObject.Value)
		}
	}
	return schemas
}

func TestWriteSchemasGoldenAndRoundTrip(t *testing.T) {
	canonical := fullWriterModel()
	unsorted := unsortedWriterModel(canonical)
	written := beringhcl.WriteSchemas(unsorted)
	want := readWriterFixture(t, "full.golden.hcl")
	if !bytes.Equal(written, want) {
		t.Fatalf("WriteSchemas() =\n%s\nwant golden\n%s", written, want)
	}
	formatted, formatDiagnostics := beringhcl.Format(written, "canonical.hcl")
	if len(formatDiagnostics) != 0 || !bytes.Equal(formatted, written) {
		t.Fatalf("canonical output is not formatter-stable: %#v\n%s", formatDiagnostics, formatted)
	}
	if unsorted[0].Name != "public" || unsorted[1].Name != "app" {
		t.Fatalf("WriteSchemas mutated input schema order: %s, %s", unsorted[0].Name, unsorted[1].Name)
	}
	public := unsorted[0]
	users := public.Tables[0]
	if users.Name != "users" || users.Checks[0].Name != "id_positive" ||
		users.Indexes[0].Name != "users_legacy_idx" {
		t.Fatalf("WriteSchemas mutated input table ordering: %#v", users)
	}
	decoded := decodeWrittenSchemas(t, written)
	if !reflect.DeepEqual(decoded, canonical) {
		t.Fatalf("decoded canonical model = %#v\nwant %#v", decoded, canonical)
	}
	if second := beringhcl.WriteSchemas(decoded); !bytes.Equal(second, want) {
		t.Fatalf("WriteSchemas(decoded) is not idempotent:\n%s", second)
	}
}

func TestWriteSchemasMinimalAndEmpty(t *testing.T) {
	minimal := []relational.Schema{{Name: "minimal"}}
	written := beringhcl.WriteSchemas(minimal)
	want := readWriterFixture(t, "minimal.golden.hcl")
	if !bytes.Equal(written, want) {
		t.Fatalf("WriteSchemas(minimal) =\n%s\nwant\n%s", written, want)
	}
	if empty := beringhcl.WriteSchemas(nil); len(empty) != 0 {
		t.Fatalf("WriteSchemas(nil) = %q, want empty", empty)
	}
}

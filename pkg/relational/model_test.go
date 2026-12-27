package relational

import (
	"errors"
	"testing"
)

func validType() TypeRef {
	return TypeRef{Name: "integer"}
}

func validColumn(name string) Column {
	column := Column{Name: name, Type: validType(), Nullable: true}
	return column
}

func TestTypeRefValidate(t *testing.T) {
	cases := []struct {
		name    string
		typeRef TypeRef
		valid   bool
	}{
		{name: "valid qualified", typeRef: TypeRef{
			Name: "geometry", Schema: "gis", Modifiers: []string{"PointZ", "4326"}, ArrayDimensions: 1,
		}, valid: true},
		{name: "valid multi-word", typeRef: TypeRef{Name: "timestamp with time zone"}, valid: true},
		{name: "empty name", typeRef: TypeRef{Name: ""}},
		{name: "invalid schema", typeRef: TypeRef{Name: "integer", Schema: " bad"}},
		{name: "invalid modifier", typeRef: TypeRef{Name: "integer", Modifiers: []string{"10 "}}},
		{name: "negative arrays", typeRef: TypeRef{Name: "integer", ArrayDimensions: -1}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.typeRef.Validate()
			if testCase.valid && err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if !testCase.valid && !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}
}

func TestIdentityAndColumnValidate(t *testing.T) {
	identity := Identity{Kind: IdentityAlways, Start: int64Ptr(1), Increment: int64Ptr(1)}
	if err := identity.Validate(); err != nil {
		t.Fatalf("Identity.Validate() error = %v", err)
	}
	for _, testCase := range []struct {
		name     string
		identity Identity
		valid    bool
	}{
		{name: "by default", identity: Identity{Kind: IdentityByDefault}, valid: true},
		{name: "invalid kind", identity: Identity{Kind: "sometimes"}},
		{name: "zero increment", identity: Identity{Kind: IdentityAlways, Increment: int64Ptr(0)}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.identity.Validate()
			if testCase.valid && err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if !testCase.valid && !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}

	validColumns := []struct {
		name   string
		column Column
	}{
		{name: "plain nullable", column: Column{Name: "name", Type: TypeRef{Name: "text"}, Nullable: true}},
		{name: "identity", column: Column{
			Name: "id", Type: TypeRef{Name: "bigint"}, Identity: &Identity{Kind: IdentityAlways},
		}},
		{name: "serial", column: Column{Name: "id", Type: TypeRef{Name: "integer"}, Serial: SerialNormal}},
		{name: "serial big", column: Column{Name: "id", Type: TypeRef{Name: "bigint"}, Serial: SerialBig}},
		{name: "serial small", column: Column{Name: "id", Type: TypeRef{Name: "smallint"}, Serial: SerialSmall}},
	}
	for _, testCase := range validColumns {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.column.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
		})
	}
	invalidColumns := []struct {
		name   string
		column Column
	}{
		{name: "empty name", column: Column{Name: "", Type: validType()}},
		{name: "invalid type", column: Column{Name: "id", Type: TypeRef{Name: ""}}},
		{name: "blank default", column: Column{Name: "id", Type: validType(), Default: "   "}},
		{name: "identity and serial", column: Column{
			Name: "id", Type: validType(), Identity: &Identity{Kind: IdentityAlways}, Serial: SerialNormal,
		}},
		{name: "identity invalid", column: Column{Name: "id", Type: validType(), Identity: &Identity{Kind: "bad"}}},
		{name: "identity array", column: Column{
			Name: "id", Type: TypeRef{Name: "integer", ArrayDimensions: 1},
			Identity: &Identity{Kind: IdentityAlways},
		}},
		{name: "identity text", column: Column{
			Name: "id", Type: TypeRef{Name: "text"}, Identity: &Identity{Kind: IdentityAlways},
		}},
		{name: "serial invalid", column: Column{Name: "id", Type: validType(), Serial: "huge"}},
		{name: "serial array", column: Column{
			Name: "id", Type: TypeRef{Name: "integer", ArrayDimensions: 1}, Serial: SerialNormal,
		}},
		{name: "serial text", column: Column{Name: "id", Type: TypeRef{Name: "text"}, Serial: SerialNormal}},
	}
	for _, testCase := range invalidColumns {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.column.Validate(); !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}
}

func TestConstraintValidate(t *testing.T) {
	if err := (PrimaryKey{Name: "users_primary", Columns: []string{"id"}}).Validate(); err != nil {
		t.Fatalf("PrimaryKey.Validate() error = %v", err)
	}
	if err := (PrimaryKey{Columns: []string{"id"}}).Validate(); err != nil {
		t.Fatalf("PrimaryKey.Validate() without name error = %v", err)
	}
	for _, pk := range []PrimaryKey{
		{Name: " bad", Columns: []string{"id"}},
		{Columns: nil},
		{Columns: []string{" id"}},
		{Columns: []string{"id", "id"}},
	} {
		if err := pk.Validate(); !errors.Is(err, ErrInvalidModel) {
			t.Fatalf("PrimaryKey.Validate() error = %v, want ErrInvalidModel", err)
		}
	}

	validForeignKey := ForeignKey{
		Name: "fk", Schema: "public", Table: "users", Columns: []string{"id"},
		RefColumns: []string{"id"}, OnDelete: SetNull, OnUpdate: Restrict, Match: "simple",
	}
	if err := validForeignKey.Validate(); err != nil {
		t.Fatalf("ForeignKey.Validate() error = %v", err)
	}
	optionalForeignKey := ForeignKey{
		Name: "fk", Schema: "public", Table: "users", Columns: []string{"id"}, RefColumns: []string{"id"},
	}
	if err := optionalForeignKey.Validate(); err != nil {
		t.Fatalf("ForeignKey.Validate() optional error = %v", err)
	}
	for _, match := range []string{"full", "partial"} {
		optionalForeignKey.Match = match
		if err := optionalForeignKey.Validate(); err != nil {
			t.Fatalf("ForeignKey.Validate() match %q error = %v", match, err)
		}
	}
	invalidForeignKeys := []ForeignKey{
		{Name: "", Schema: "public", Table: "users", Columns: []string{"id"}, RefColumns: []string{"id"}},
		{Name: "fk", Schema: "", Table: "users", Columns: []string{"id"}, RefColumns: []string{"id"}},
		{Name: "fk", Schema: "public", Table: "", Columns: []string{"id"}, RefColumns: []string{"id"}},
		{Name: "fk", Schema: "public", Table: "users", Columns: nil, RefColumns: []string{"id"}},
		{Name: "fk", Schema: "public", Table: "users", Columns: []string{"id"}, RefColumns: []string{"id", "other"}},
		{Name: "fk", Schema: "public", Table: "users", Columns: []string{"id"}, RefColumns: nil},
		{Name: "fk", Schema: "public", Table: "users", Columns: []string{"id"},
			RefColumns: []string{"id"}, OnDelete: "explode"},
		{Name: "fk", Schema: "public", Table: "users", Columns: []string{"id"},
			RefColumns: []string{"id"}, OnUpdate: "explode"},
		{Name: "fk", Schema: "public", Table: "users", Columns: []string{"id"}, RefColumns: []string{"id"}, Match: "regex"},
	}
	for n, foreignKey := range invalidForeignKeys {
		if err := foreignKey.Validate(); !errors.Is(err, ErrInvalidModel) {
			t.Fatalf("invalid ForeignKey %d error = %v, want ErrInvalidModel", n, err)
		}
	}
	// Exercise the remaining valid reference actions.
	for _, action := range []ReferenceAction{NoAction, Restrict, Cascade, SetNull, SetDefault} {
		validForeignKey.OnDelete = action
		validForeignKey.OnUpdate = action
		if err := validForeignKey.Validate(); err != nil {
			t.Fatalf("ForeignKey.Validate(%q) error = %v", action, err)
		}
	}

	if err := (UniqueConstraint{Name: "uq", Columns: []string{"email"}}).Validate(); err != nil {
		t.Fatalf("UniqueConstraint.Validate() error = %v", err)
	}
	for _, unique := range []UniqueConstraint{
		{Name: "", Columns: []string{"email"}},
		{Name: "uq", Columns: nil},
		{Name: "uq", Columns: []string{"email", "email"}},
	} {
		if err := unique.Validate(); !errors.Is(err, ErrInvalidModel) {
			t.Fatalf("UniqueConstraint.Validate() error = %v, want ErrInvalidModel", err)
		}
	}
	if err := (CheckConstraint{Name: "ck", Expression: "price > 0"}).Validate(); err != nil {
		t.Fatalf("CheckConstraint.Validate() error = %v", err)
	}
	for _, check := range []CheckConstraint{
		{Name: "", Expression: "price > 0"},
		{Name: "ck", Expression: "   "},
	} {
		if err := check.Validate(); !errors.Is(err, ErrInvalidModel) {
			t.Fatalf("CheckConstraint.Validate() error = %v, want ErrInvalidModel", err)
		}
	}
}

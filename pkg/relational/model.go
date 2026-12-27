package relational

// TypeRef is a generic database type reference preserving qualification,
// modifiers and array dimensions.
type TypeRef struct {
	Name            string
	Schema          string
	Modifiers       []string
	ArrayDimensions int
}

// IdentityKind is the generated identity mode of a column.
type IdentityKind string

const (
	// IdentityAlways generates values always.
	IdentityAlways IdentityKind = "always"
	// IdentityByDefault generates values unless explicitly provided.
	IdentityByDefault IdentityKind = "by_default"
)

// Identity describes a generated identity column with optional sequence options.
type Identity struct {
	Kind      IdentityKind
	Start     *int64
	Increment *int64
}

// SerialKind marks a serial-origin column.
type SerialKind string

const (
	// SerialSmall is a smallserial column.
	SerialSmall SerialKind = "small"
	// SerialNormal is a serial column.
	SerialNormal SerialKind = "normal"
	// SerialBig is a bigserial column.
	SerialBig SerialKind = "big"
)

// Column describes a relational table column.
type Column struct {
	Name     string
	Type     TypeRef
	Nullable bool
	Default  string
	Identity *Identity
	Serial   SerialKind
	Comment  string
}

// PrimaryKey describes a table primary key.
type PrimaryKey struct {
	Name    string
	Columns []string
}

// ReferenceAction is a foreign key referential action.
type ReferenceAction string

const (
	// NoAction performs no action.
	NoAction ReferenceAction = "no_action"
	// Restrict restricts the operation.
	Restrict ReferenceAction = "restrict"
	// Cascade cascades the operation.
	Cascade ReferenceAction = "cascade"
	// SetNull sets referencing columns to null.
	SetNull ReferenceAction = "set_null"
	// SetDefault sets referencing columns to their defaults.
	SetDefault ReferenceAction = "set_default"
)

// ForeignKey describes a foreign key constraint.
type ForeignKey struct {
	Name       string
	Schema     string
	Table      string
	Columns    []string
	RefColumns []string
	OnDelete   ReferenceAction
	OnUpdate   ReferenceAction
	Match      string
}

// UniqueConstraint describes a unique constraint on local columns.
type UniqueConstraint struct {
	Name    string
	Columns []string
}

// CheckConstraint describes a check expression.
type CheckConstraint struct {
	Name       string
	Expression string
}

// Table describes a relational table.
type Table struct {
	Schema            string
	Name              string
	Columns           []Column
	PrimaryKey        *PrimaryKey
	ForeignKeys       []ForeignKey
	UniqueConstraints []UniqueConstraint
	Checks            []CheckConstraint
	Indexes           []Index
	Comment           string
}

// Schema is a relational schema container.
type Schema struct {
	Name       string
	Comment    string
	Tables     []Table
	Sequences  []Sequence
	Extensions []Extension
	EnumTypes  []EnumType
}

package relational

import "fmt"

// IndexOrder is the sort direction of an index entry.
type IndexOrder string

const (
	// IndexOrderAsc is ascending order.
	IndexOrderAsc IndexOrder = "asc"
	// IndexOrderDesc is descending order.
	IndexOrderDesc IndexOrder = "desc"
)

// NullsOrder is the null placement of an index entry.
type NullsOrder string

const (
	// NullsFirst places nulls first.
	NullsFirst NullsOrder = "first"
	// NullsLast places nulls last.
	NullsLast NullsOrder = "last"
)

// IndexEntry is one indexed column or expression with optional operator class
// and ordering.
type IndexEntry struct {
	Column     string
	Expression string
	OpClass    string
	Order      IndexOrder
	Nulls      NullsOrder
}

// Index describes a relational index.
type Index struct {
	Name      string
	Unique    bool
	Method    string
	Entries   []IndexEntry
	Include   []string
	Predicate string
	Comment   string
}

// EffectiveMethod returns the index access method, defaulting to btree.
func (i Index) EffectiveMethod() string {
	if i.Method == "" {
		return "btree"
	}
	return i.Method
}

// Validate checks the index fields and entry combinations against the data
// model constraints.
func (i Index) Validate() error {
	if err := validateName("Index.name", i.Name); err != nil {
		return err
	}
	if err := validateOptionalToken("Index.method", i.Method); err != nil {
		return err
	}
	if len(i.Entries) == 0 {
		return invalid("Index.entries must not be empty")
	}
	for n, entry := range i.Entries {
		hasColumn := entry.Column != ""
		hasExpression := entry.Expression != ""
		if hasColumn == hasExpression {
			return invalid("Index.entries[%d] must set exactly one of column or expression", n)
		}
		if hasColumn {
			if err := validateName(fmt.Sprintf("Index.entries[%d].column", n), entry.Column); err != nil {
				return err
			}
		} else if err := validateOptionalExpression(
			fmt.Sprintf("Index.entries[%d].expression", n), entry.Expression,
		); err != nil {
			return err
		}
		if err := validateOptionalToken(fmt.Sprintf("Index.entries[%d].opclass", n), entry.OpClass); err != nil {
			return err
		}
		switch entry.Order {
		case "", IndexOrderAsc, IndexOrderDesc:
		default:
			return invalid("Index.entries[%d].order must be asc or desc", n)
		}
		switch entry.Nulls {
		case "", NullsFirst, NullsLast:
		default:
			return invalid("Index.entries[%d].nulls must be first or last", n)
		}
	}
	for n, column := range i.Include {
		if err := validateName(fmt.Sprintf("Index.include[%d]", n), column); err != nil {
			return err
		}
	}
	if err := validateOptionalExpression("Index.predicate", i.Predicate); err != nil {
		return err
	}
	return nil
}

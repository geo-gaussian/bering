package relational

import "fmt"

// Validate checks a type reference against the generic type model rules.
func (t TypeRef) Validate() error {
	if err := validateName("TypeRef.name", t.Name); err != nil {
		return err
	}
	if t.Schema != "" {
		if err := validateName("TypeRef.schema", t.Schema); err != nil {
			return err
		}
	}
	for n, modifier := range t.Modifiers {
		if err := validateName(fmt.Sprintf("TypeRef.modifiers[%d]", n), modifier); err != nil {
			return err
		}
	}
	if t.ArrayDimensions < 0 {
		return invalid("TypeRef.array_dimensions must not be negative")
	}
	return nil
}

// Validate checks an identity declaration.
func (i Identity) Validate() error {
	switch i.Kind {
	case IdentityAlways, IdentityByDefault:
	default:
		return invalid("Identity.kind must be always or by_default")
	}
	if i.Increment != nil && *i.Increment == 0 {
		return invalid("Identity.increment must not be zero")
	}
	return nil
}

// Validate checks column fields and identity/serial compatibility.
func (c Column) Validate() error {
	if err := validateName("Column.name", c.Name); err != nil {
		return err
	}
	if err := c.Type.Validate(); err != nil {
		return err
	}
	if err := validateOptionalExpression("Column.default", c.Default); err != nil {
		return err
	}
	if c.Identity != nil {
		if c.Serial != "" {
			return invalid("Column cannot set both identity and serial")
		}
		if err := c.Identity.Validate(); err != nil {
			return err
		}
		if c.Type.ArrayDimensions != 0 {
			return invalid("Column.identity is not allowed on array columns")
		}
		if !integerType(c.Type.Name) {
			return invalid("Column.identity requires an integer-like type")
		}
	}
	if c.Serial != "" {
		switch c.Serial {
		case SerialSmall, SerialNormal, SerialBig:
		default:
			return invalid("Column.serial must be small, normal or big")
		}
		if c.Type.ArrayDimensions != 0 {
			return invalid("Column.serial is not allowed on array columns")
		}
		if !integerType(c.Type.Name) {
			return invalid("Column.serial requires an integer-like type")
		}
	}
	return nil
}

func integerType(name string) bool {
	switch name {
	case "smallint", "integer", "int", "bigint", "int2", "int4", "int8":
		return true
	default:
		return false
	}
}

// Validate checks primary key fields and column uniqueness.
func (p PrimaryKey) Validate() error {
	if p.Name != "" {
		if err := validateName("PrimaryKey.name", p.Name); err != nil {
			return err
		}
	}
	return validateNameList("PrimaryKey.columns", p.Columns)
}

func validateReferenceAction(field string, action ReferenceAction) error {
	switch action {
	case "", NoAction, Restrict, Cascade, SetNull, SetDefault:
		return nil
	default:
		return invalid("%s must be a valid reference action", field)
	}
}

// Validate checks foreign key names, column lists, actions and match mode.
func (f ForeignKey) Validate() error {
	if err := validateName("ForeignKey.name", f.Name); err != nil {
		return err
	}
	if err := validateName("ForeignKey.schema", f.Schema); err != nil {
		return err
	}
	if err := validateName("ForeignKey.table", f.Table); err != nil {
		return err
	}
	if err := validateNameList("ForeignKey.columns", f.Columns); err != nil {
		return err
	}
	if err := validateNameList("ForeignKey.ref_columns", f.RefColumns); err != nil {
		return err
	}
	if len(f.Columns) != len(f.RefColumns) {
		return invalid("ForeignKey.columns and ForeignKey.ref_columns must have equal lengths")
	}
	if err := validateReferenceAction("ForeignKey.on_delete", f.OnDelete); err != nil {
		return err
	}
	if err := validateReferenceAction("ForeignKey.on_update", f.OnUpdate); err != nil {
		return err
	}
	switch f.Match {
	case "", "full", "partial", "simple":
	default:
		return invalid("ForeignKey.match must be full, partial or simple")
	}
	return nil
}

// Validate checks a unique constraint.
func (u UniqueConstraint) Validate() error {
	if err := validateName("UniqueConstraint.name", u.Name); err != nil {
		return err
	}
	return validateNameList("UniqueConstraint.columns", u.Columns)
}

// Validate checks a check constraint.
func (c CheckConstraint) Validate() error {
	if err := validateName("CheckConstraint.name", c.Name); err != nil {
		return err
	}
	return validateRequiredExpression("CheckConstraint.expression", c.Expression)
}

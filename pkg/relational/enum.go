package relational

import "fmt"

// EnumType describes a named enum type with ordered labels.
type EnumType struct {
	Schema  string
	Name    string
	Values  []string
	Comment string
}

// Validate checks enum names and labels against the data model.
func (e EnumType) Validate() error {
	if err := validateName("EnumType.schema", e.Schema); err != nil {
		return err
	}
	if err := validateName("EnumType.name", e.Name); err != nil {
		return err
	}
	if len(e.Values) == 0 {
		return invalid("EnumType.values must not be empty")
	}
	seen := make(map[string]struct{}, len(e.Values))
	for n, value := range e.Values {
		if err := validateName(fmt.Sprintf("EnumType.values[%d]", n), value); err != nil {
			return err
		}
		if _, duplicate := seen[value]; duplicate {
			return invalid("EnumType.values[%d] duplicates %q", n, value)
		}
		seen[value] = struct{}{}
	}
	return nil
}

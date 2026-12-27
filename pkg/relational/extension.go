package relational

// Extension describes an installed database extension declaration.
type Extension struct {
	Schema  string
	Name    string
	Version string
	Comment string
}

// Validate checks extension names and version text against the data model.
func (e Extension) Validate() error {
	if err := validateName("Extension.schema", e.Schema); err != nil {
		return err
	}
	if err := validateName("Extension.name", e.Name); err != nil {
		return err
	}
	if err := validateOptionalToken("Extension.version", e.Version); err != nil {
		return err
	}
	return nil
}

package relational

func hasColumn(columns []Column, name string) bool {
	for _, column := range columns {
		if column.Name == name {
			return true
		}
	}
	return false
}

func sameColumnSet(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	seen := make(map[string]struct{}, len(left))
	for _, value := range left {
		seen[value] = struct{}{}
	}
	for _, value := range right {
		if _, ok := seen[value]; !ok {
			return false
		}
	}
	return true
}

func targetHasUnique(target Table, columns []string) bool {
	if target.PrimaryKey != nil && sameColumnSet(target.PrimaryKey.Columns, columns) {
		return true
	}
	for _, unique := range target.UniqueConstraints {
		if sameColumnSet(unique.Columns, columns) {
			return true
		}
	}
	return false
}

// Validate checks table fields, constraints, expressions and references.
func (t Table) Validate() error {
	if err := validateName("Table.schema", t.Schema); err != nil {
		return err
	}
	if err := validateName("Table.name", t.Name); err != nil {
		return err
	}
	if len(t.Columns) == 0 {
		return invalid("Table.columns must not be empty")
	}
	columns := make(map[string]struct{}, len(t.Columns))
	for _, column := range t.Columns {
		if err := column.Validate(); err != nil {
			return err
		}
		if _, duplicate := columns[column.Name]; duplicate {
			return invalid("Table.columns duplicates %q", column.Name)
		}
		columns[column.Name] = struct{}{}
	}
	names := make(map[string]struct{})
	checkName := func(name string) error {
		if name == "" {
			return nil
		}
		if _, duplicate := names[name]; duplicate {
			return invalid("Table constraint or index name duplicates %q", name)
		}
		names[name] = struct{}{}
		return nil
	}
	for _, foreignKey := range t.ForeignKeys {
		if err := foreignKey.Validate(); err != nil {
			return err
		}
		if err := checkName(foreignKey.Name); err != nil {
			return err
		}
		for _, column := range foreignKey.Columns {
			if _, ok := columns[column]; !ok {
				return invalid("Table.foreign_keys references unknown column %q", column)
			}
		}
	}
	for _, unique := range t.UniqueConstraints {
		if err := unique.Validate(); err != nil {
			return err
		}
		if err := checkName(unique.Name); err != nil {
			return err
		}
		for _, column := range unique.Columns {
			if _, ok := columns[column]; !ok {
				return invalid("Table.unique_constraints references unknown column %q", column)
			}
		}
	}
	for _, check := range t.Checks {
		if err := check.Validate(); err != nil {
			return err
		}
		if err := checkName(check.Name); err != nil {
			return err
		}
	}
	for _, index := range t.Indexes {
		if err := index.Validate(); err != nil {
			return err
		}
		if err := checkName(index.Name); err != nil {
			return err
		}
		for _, entry := range index.Entries {
			if entry.Column != "" && !hasColumn(t.Columns, entry.Column) {
				return invalid("Table.indexes references unknown column %q", entry.Column)
			}
		}
		for _, column := range index.Include {
			if !hasColumn(t.Columns, column) {
				return invalid("Table.indexes include references unknown column %q", column)
			}
		}
	}
	if t.PrimaryKey != nil {
		if err := t.PrimaryKey.Validate(); err != nil {
			return err
		}
		if err := checkName(t.PrimaryKey.Name); err != nil {
			return err
		}
		for _, column := range t.PrimaryKey.Columns {
			if _, ok := columns[column]; !ok {
				return invalid("Table.primary_key references unknown column %q", column)
			}
		}
	}
	return nil
}

// Validate checks schema names, contained objects, schema-wide index names and
// foreign key targets that are declared in the same schema.
func (s Schema) Validate() error {
	if err := validateName("Schema.name", s.Name); err != nil {
		return err
	}
	tables := make(map[string]Table, len(s.Tables))
	for _, table := range s.Tables {
		if table.Schema != s.Name {
			return invalid("Table.schema %q does not match Schema.name %q", table.Schema, s.Name)
		}
		if err := table.Validate(); err != nil {
			return err
		}
		if _, duplicate := tables[table.Name]; duplicate {
			return invalid("Schema.tables duplicates %q", table.Name)
		}
		tables[table.Name] = table
	}
	indexes := make(map[string]struct{})
	for _, table := range s.Tables {
		for _, index := range table.Indexes {
			if _, duplicate := indexes[index.Name]; duplicate {
				return invalid("Schema index names duplicate %q", index.Name)
			}
			indexes[index.Name] = struct{}{}
		}
	}
	sequences := make(map[string]struct{})
	for _, sequence := range s.Sequences {
		if err := sequence.Validate(); err != nil {
			return err
		}
		if _, duplicate := sequences[sequence.Name]; duplicate {
			return invalid("Schema.sequences duplicates %q", sequence.Name)
		}
		sequences[sequence.Name] = struct{}{}
	}
	extensions := make(map[string]struct{})
	for _, extension := range s.Extensions {
		if err := extension.Validate(); err != nil {
			return err
		}
		if _, duplicate := extensions[extension.Name]; duplicate {
			return invalid("Schema.extensions duplicates %q", extension.Name)
		}
		extensions[extension.Name] = struct{}{}
	}
	enumTypes := make(map[string]struct{})
	for _, enumType := range s.EnumTypes {
		if err := enumType.Validate(); err != nil {
			return err
		}
		if _, duplicate := enumTypes[enumType.Name]; duplicate {
			return invalid("Schema.enum_types duplicates %q", enumType.Name)
		}
		enumTypes[enumType.Name] = struct{}{}
	}
	for _, table := range s.Tables {
		for _, foreignKey := range table.ForeignKeys {
			if foreignKey.Schema != s.Name {
				continue
			}
			target, ok := tables[foreignKey.Table]
			if !ok {
				return invalid("ForeignKey references unknown table %q", foreignKey.Table)
			}
			for _, column := range foreignKey.RefColumns {
				if !hasColumn(target.Columns, column) {
					return invalid("ForeignKey references unknown column %q", column)
				}
			}
			if !targetHasUnique(target, foreignKey.RefColumns) {
				return invalid("ForeignKey ref_columns on %q are not unique", foreignKey.Table)
			}
		}
	}
	return nil
}

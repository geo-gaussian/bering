package postgres

import (
	"context"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const catalogSchemasQuery = "SELECT n.nspname, " +
	"COALESCE(pg_catalog.obj_description(n.oid, 'pg_namespace'), '') " +
	"FROM pg_catalog.pg_namespace AS n " +
	"WHERE n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast') " +
	"AND n.nspname !~ '^pg_(temp|toast_temp)_' " +
	"ORDER BY n.nspname"

const catalogTablesQuery = "SELECT n.nspname, c.relname, " +
	"COALESCE(pg_catalog.obj_description(c.oid, 'pg_class'), '') " +
	"FROM pg_catalog.pg_class AS c " +
	"JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace " +
	"WHERE c.relkind = 'r' " +
	"AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast') " +
	"AND n.nspname !~ '^pg_(temp|toast_temp)_' " +
	"AND NOT EXISTS (" +
	"SELECT 1 FROM pg_catalog.pg_depend AS extension_dep " +
	"WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass " +
	"AND extension_dep.objid = c.oid AND extension_dep.deptype = 'e') " +
	"ORDER BY n.nspname, c.relname"

const catalogColumnsQuery = "SELECT n.nspname, c.relname, a.attname, " +
	"pg_catalog.format_type(a.atttypid, a.atttypmod), NOT a.attnotnull, " +
	"COALESCE(pg_catalog.pg_get_expr(default_value.adbin, default_value.adrelid), ''), " +
	"a.attidentity::text, identity_sequence.seqstart, identity_sequence.seqincrement, (" +
	"a.attidentity = '' " +
	"AND COALESCE(pg_catalog.pg_get_expr(default_value.adbin, default_value.adrelid), '') " +
	"LIKE 'nextval(%' " +
	"AND EXISTS (SELECT 1 FROM pg_catalog.pg_depend AS serial_dep " +
	"JOIN pg_catalog.pg_class AS serial_sequence " +
	"ON serial_sequence.oid = serial_dep.objid AND serial_sequence.relkind = 'S' " +
	"WHERE serial_dep.classid = 'pg_catalog.pg_class'::regclass " +
	"AND serial_dep.refclassid = 'pg_catalog.pg_class'::regclass " +
	"AND serial_dep.refobjid = a.attrelid AND serial_dep.refobjsubid = a.attnum " +
	"AND serial_dep.deptype = 'a')) AS is_serial, " +
	"COALESCE(pg_catalog.col_description(a.attrelid, a.attnum), '') " +
	"FROM pg_catalog.pg_attribute AS a " +
	"JOIN pg_catalog.pg_class AS c ON c.oid = a.attrelid " +
	"JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace " +
	"LEFT JOIN pg_catalog.pg_attrdef AS default_value " +
	"ON default_value.adrelid = a.attrelid AND default_value.adnum = a.attnum " +
	"LEFT JOIN pg_catalog.pg_depend AS identity_dep " +
	"ON identity_dep.classid = 'pg_catalog.pg_class'::regclass " +
	"AND identity_dep.refclassid = 'pg_catalog.pg_class'::regclass " +
	"AND identity_dep.refobjid = a.attrelid AND identity_dep.refobjsubid = a.attnum " +
	"AND identity_dep.deptype = 'i' " +
	"LEFT JOIN pg_catalog.pg_class AS identity_class " +
	"ON identity_class.oid = identity_dep.objid AND identity_class.relkind = 'S' " +
	"LEFT JOIN pg_catalog.pg_sequence AS identity_sequence " +
	"ON identity_sequence.seqrelid = identity_class.oid " +
	"WHERE c.relkind = 'r' AND a.attnum > 0 AND NOT a.attisdropped " +
	"AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast') " +
	"AND n.nspname !~ '^pg_(temp|toast_temp)_' " +
	"AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_depend AS extension_dep " +
	"WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass " +
	"AND extension_dep.objid = c.oid AND extension_dep.deptype = 'e') " +
	"ORDER BY n.nspname, c.relname, a.attnum"

type catalogSchemaRow struct {
	Name    string
	Comment string
}

type catalogTableRow struct {
	Schema  string
	Name    string
	Comment string
}

type catalogColumnRow struct {
	Schema            string
	Table             string
	Name              string
	Type              string
	Nullable          bool
	Default           string
	IdentityKind      string
	IdentityStart     pgtype.Int8
	IdentityIncrement pgtype.Int8
	Serial            bool
	Comment           string
}

type catalogTableKey struct {
	schema string
	name   string
}

func inspectCoreCatalog(ctx context.Context, session catalogSession) ([]relational.Schema, error) {
	schemas, err := queryCatalogRows(ctx, session, "schemas", catalogSchemasQuery, scanCatalogSchema)
	if err != nil {
		return nil, err
	}
	tables, err := queryCatalogRows(ctx, session, "tables", catalogTablesQuery, scanCatalogTable)
	if err != nil {
		return nil, err
	}
	columns, err := queryCatalogRows(ctx, session, "columns", catalogColumnsQuery, scanCatalogColumn)
	if err != nil {
		return nil, err
	}
	return buildCatalogModel(schemas, tables, columns)
}

func queryCatalogRows[T any](
	ctx context.Context, session catalogSession, subject, query string,
	scan func(pgx.Rows) (T, error),
) ([]T, error) {
	rows, err := session.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("inspect %s: %w", subject, err)
	}
	defer rows.Close()
	var values []T
	for rows.Next() {
		value, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("inspect %s: %w", subject, err)
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("inspect %s: %w", subject, err)
	}
	return values, nil
}

func scanCatalogSchema(rows pgx.Rows) (catalogSchemaRow, error) {
	var row catalogSchemaRow
	if err := rows.Scan(&row.Name, &row.Comment); err != nil {
		return row, err
	}
	return row, nil
}

func scanCatalogTable(rows pgx.Rows) (catalogTableRow, error) {
	var row catalogTableRow
	if err := rows.Scan(&row.Schema, &row.Name, &row.Comment); err != nil {
		return row, err
	}
	return row, nil
}

func scanCatalogColumn(rows pgx.Rows) (catalogColumnRow, error) {
	var row catalogColumnRow
	if err := rows.Scan(
		&row.Schema, &row.Table, &row.Name, &row.Type, &row.Nullable, &row.Default,
		&row.IdentityKind, &row.IdentityStart, &row.IdentityIncrement, &row.Serial, &row.Comment,
	); err != nil {
		return row, err
	}
	return row, nil
}

func buildCatalogModel(
	schemas []catalogSchemaRow, tables []catalogTableRow, columns []catalogColumnRow,
) ([]relational.Schema, error) {
	result := make([]relational.Schema, 0, len(schemas))
	schemaIndexes := make(map[string]int, len(schemas))
	for _, row := range schemas {
		if _, duplicate := schemaIndexes[row.Name]; duplicate {
			return nil, fmt.Errorf("duplicate schema %q in catalog", row.Name)
		}
		schemaIndexes[row.Name] = len(result)
		result = append(result, relational.Schema{Name: row.Name, Comment: row.Comment})
	}
	tableIndexes := make(map[catalogTableKey]int, len(tables))
	for _, row := range tables {
		schemaIndex, ok := schemaIndexes[row.Schema]
		if !ok {
			return nil, fmt.Errorf("table %q references unknown schema %q", row.Name, row.Schema)
		}
		key := catalogTableKey{schema: row.Schema, name: row.Name}
		if _, duplicate := tableIndexes[key]; duplicate {
			return nil, fmt.Errorf("duplicate table %s.%s in catalog", row.Schema, row.Name)
		}
		result[schemaIndex].Tables = append(result[schemaIndex].Tables, relational.Table{
			Schema: row.Schema, Name: row.Name, Comment: row.Comment,
		})
		tableIndexes[key] = len(result[schemaIndex].Tables) - 1
	}
	for _, row := range columns {
		schemaIndex, ok := schemaIndexes[row.Schema]
		if !ok {
			return nil, fmt.Errorf("column %q references unknown schema %q", row.Name, row.Schema)
		}
		tableIndex, ok := tableIndexes[catalogTableKey{schema: row.Schema, name: row.Table}]
		if !ok {
			return nil, fmt.Errorf("column %q references unknown table %s.%s", row.Name, row.Schema, row.Table)
		}
		column, err := row.toRelational()
		if err != nil {
			return nil, err
		}
		table := &result[schemaIndex].Tables[tableIndex]
		table.Columns = append(table.Columns, column)
	}
	return result, nil
}

func (row catalogColumnRow) toRelational() (relational.Column, error) {
	typeRef, err := relational.ParseType(row.Type)
	if err != nil {
		return relational.Column{}, fmt.Errorf("column %q has invalid type %q: %w", row.Name, row.Type, err)
	}
	column := relational.Column{
		Name: row.Name, Type: typeRef, Nullable: row.Nullable, Default: row.Default, Comment: row.Comment,
	}
	if row.IdentityKind != "" {
		var kind relational.IdentityKind
		switch row.IdentityKind {
		case "a":
			kind = relational.IdentityAlways
		case "d":
			kind = relational.IdentityByDefault
		default:
			return relational.Column{}, fmt.Errorf("column %q has unsupported identity kind %q", row.Name, row.IdentityKind)
		}
		identity := &relational.Identity{Kind: kind}
		if row.IdentityStart.Valid && row.IdentityStart.Int64 != 1 {
			value := row.IdentityStart.Int64
			identity.Start = &value
		}
		if row.IdentityIncrement.Valid && row.IdentityIncrement.Int64 != 1 {
			value := row.IdentityIncrement.Int64
			identity.Increment = &value
		}
		column.Identity = identity
		column.Default = ""
		return column, nil
	}
	if row.Serial {
		serial, err := serialKindForType(typeRef)
		if err != nil {
			return relational.Column{}, fmt.Errorf("column %q: %w", row.Name, err)
		}
		column.Serial = serial
		column.Default = ""
	}
	return column, nil
}

func serialKindForType(typeRef relational.TypeRef) (relational.SerialKind, error) {
	if typeRef.ArrayDimensions != 0 {
		return "", fmt.Errorf("serial column has unsupported type %q", typeRef.String())
	}
	switch typeRef.Name {
	case "smallint", "int2":
		return relational.SerialSmall, nil
	case "integer", "int", "int4":
		return relational.SerialNormal, nil
	case "bigint", "int8":
		return relational.SerialBig, nil
	default:
		return "", fmt.Errorf("serial column has unsupported type %q", typeRef.String())
	}
}

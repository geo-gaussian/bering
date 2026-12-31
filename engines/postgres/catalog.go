package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

//go:embed queries/schemas.sql
var catalogSchemasQuery string

//go:embed queries/tables.sql
var catalogTablesQuery string

//go:embed queries/columns.sql
var catalogColumnsQuery string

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

func catalogTablesByName(schemas []relational.Schema) map[catalogTableKey]*relational.Table {
	tables := make(map[catalogTableKey]*relational.Table)
	for schemaIndex := range schemas {
		for tableIndex := range schemas[schemaIndex].Tables {
			table := &schemas[schemaIndex].Tables[tableIndex]
			tables[catalogTableKey{schema: table.Schema, name: table.Name}] = table
		}
	}
	return tables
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

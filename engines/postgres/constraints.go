package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/jackc/pgx/v5"
)

//go:embed queries/constraints.sql
var catalogConstraintsQuery string

type catalogConstraintRow struct {
	Schema     string
	Table      string
	Name       string
	Kind       string
	Columns    []string
	RefSchema  string
	RefTable   string
	RefColumns []string
	OnDelete   string
	OnUpdate   string
	Match      string
	Expression string
}

func inspectConstraints(
	ctx context.Context, session catalogSession, schemas []relational.Schema,
) error {
	rows, err := queryCatalogRows(ctx, session, "constraints", catalogConstraintsQuery, scanCatalogConstraint)
	if err != nil {
		return err
	}
	return applyCatalogConstraints(schemas, rows)
}

func scanCatalogConstraint(rows pgx.Rows) (catalogConstraintRow, error) {
	var row catalogConstraintRow
	if err := rows.Scan(
		&row.Schema, &row.Table, &row.Name, &row.Kind, &row.Columns,
		&row.RefSchema, &row.RefTable, &row.RefColumns, &row.OnDelete,
		&row.OnUpdate, &row.Match, &row.Expression,
	); err != nil {
		return row, err
	}
	return row, nil
}

func applyCatalogConstraints(schemas []relational.Schema, rows []catalogConstraintRow) error {
	tables := make(map[catalogTableKey]*relational.Table)
	for schemaIndex := range schemas {
		for tableIndex := range schemas[schemaIndex].Tables {
			table := &schemas[schemaIndex].Tables[tableIndex]
			tables[catalogTableKey{schema: table.Schema, name: table.Name}] = table
		}
	}
	for _, row := range rows {
		table, ok := tables[catalogTableKey{schema: row.Schema, name: row.Table}]
		if !ok {
			return fmt.Errorf("constraint %q references unknown table %s.%s", row.Name, row.Schema, row.Table)
		}
		switch row.Kind {
		case "p":
			if table.PrimaryKey != nil {
				return fmt.Errorf("table %s.%s has multiple primary keys", row.Schema, row.Table)
			}
			table.PrimaryKey = &relational.PrimaryKey{Name: row.Name, Columns: row.Columns}
		case "u":
			table.UniqueConstraints = append(table.UniqueConstraints, relational.UniqueConstraint{
				Name: row.Name, Columns: row.Columns,
			})
		case "f":
			onDelete, err := postgresReferenceAction(row.OnDelete)
			if err != nil {
				return fmt.Errorf("foreign key %q: %w", row.Name, err)
			}
			onUpdate, err := postgresReferenceAction(row.OnUpdate)
			if err != nil {
				return fmt.Errorf("foreign key %q: %w", row.Name, err)
			}
			match, err := postgresMatchType(row.Match)
			if err != nil {
				return fmt.Errorf("foreign key %q: %w", row.Name, err)
			}
			table.ForeignKeys = append(table.ForeignKeys, relational.ForeignKey{
				Name: row.Name, Schema: row.RefSchema, Table: row.RefTable,
				Columns: row.Columns, RefColumns: row.RefColumns,
				OnDelete: onDelete, OnUpdate: onUpdate, Match: match,
			})
		case "c":
			table.Checks = append(table.Checks, relational.CheckConstraint{
				Name: row.Name, Expression: row.Expression,
			})
		default:
			return fmt.Errorf("constraint %q has unsupported kind %q", row.Name, row.Kind)
		}
	}
	return nil
}

func postgresReferenceAction(code string) (relational.ReferenceAction, error) {
	switch code {
	case "a":
		return relational.NoAction, nil
	case "r":
		return relational.Restrict, nil
	case "c":
		return relational.Cascade, nil
	case "n":
		return relational.SetNull, nil
	case "d":
		return relational.SetDefault, nil
	default:
		return "", fmt.Errorf("unsupported reference action %q", code)
	}
}

func postgresMatchType(code string) (string, error) {
	switch code {
	case "f":
		return "full", nil
	case "p":
		return "partial", nil
	case "s":
		return "simple", nil
	default:
		return "", fmt.Errorf("unsupported match type %q", code)
	}
}

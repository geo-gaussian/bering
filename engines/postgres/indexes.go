package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/jackc/pgx/v5"
)

//go:embed queries/indexes.sql
var catalogIndexesQuery string

type catalogIndexRow struct {
	Schema           string
	Table            string
	Name             string
	Unique           bool
	Method           string
	EntryColumns     []string
	EntryExpressions []string
	EntryOpClasses   []string
	EntryOrders      []string
	EntryNulls       []string
	Include          []string
	Predicate        string
	Comment          string
}

func inspectIndexes(
	ctx context.Context, session catalogSession, schemas []relational.Schema,
) error {
	rows, err := queryCatalogRows(ctx, session, "indexes", catalogIndexesQuery, scanCatalogIndex)
	if err != nil {
		return err
	}
	return applyCatalogIndexes(schemas, rows)
}

func scanCatalogIndex(rows pgx.Rows) (catalogIndexRow, error) {
	var row catalogIndexRow
	if err := rows.Scan(
		&row.Schema, &row.Table, &row.Name, &row.Unique, &row.Method,
		&row.EntryColumns, &row.EntryExpressions, &row.EntryOpClasses,
		&row.EntryOrders, &row.EntryNulls, &row.Include, &row.Predicate, &row.Comment,
	); err != nil {
		return row, err
	}
	return row, nil
}

func applyCatalogIndexes(schemas []relational.Schema, rows []catalogIndexRow) error {
	tables := catalogTablesByName(schemas)
	for _, row := range rows {
		table, ok := tables[catalogTableKey{schema: row.Schema, name: row.Table}]
		if !ok {
			return fmt.Errorf("index %q references unknown table %s.%s", row.Name, row.Schema, row.Table)
		}
		entries, err := indexEntries(row)
		if err != nil {
			return fmt.Errorf("index %q: %w", row.Name, err)
		}
		table.Indexes = append(table.Indexes, relational.Index{
			Name: row.Name, Unique: row.Unique, Method: row.Method, Entries: entries,
			Include: row.Include, Predicate: row.Predicate, Comment: row.Comment,
		})
	}
	return nil
}

func indexEntries(row catalogIndexRow) ([]relational.IndexEntry, error) {
	count := len(row.EntryColumns)
	if count == 0 || len(row.EntryExpressions) != count || len(row.EntryOpClasses) != count ||
		len(row.EntryOrders) != count || len(row.EntryNulls) != count {
		return nil, fmt.Errorf("invalid index entry metadata")
	}
	entries := make([]relational.IndexEntry, 0, count)
	for index := range count {
		entry := relational.IndexEntry{
			Column: row.EntryColumns[index], Expression: row.EntryExpressions[index],
			OpClass: row.EntryOpClasses[index], Order: relational.IndexOrder(row.EntryOrders[index]),
			Nulls: relational.NullsOrder(row.EntryNulls[index]),
		}
		if (entry.Column == "") == (entry.Expression == "") {
			return nil, fmt.Errorf("entry %d must set exactly one of column or expression", index)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

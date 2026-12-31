package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/jackc/pgx/v5"
)

//go:embed queries/sequences.sql
var catalogSequencesQuery string

type catalogSequenceRow struct {
	Schema      string
	Name        string
	Comment     string
	DataType    string
	Start       int64
	Increment   int64
	MinValue    int64
	MaxValue    int64
	Cache       int64
	Cycle       bool
	OwnerSchema string
	OwnerTable  string
	OwnerColumn string
}

func inspectSequences(
	ctx context.Context, session catalogSession, schemas []relational.Schema,
) error {
	rows, err := queryCatalogRows(ctx, session, "sequences", catalogSequencesQuery, scanCatalogSequence)
	if err != nil {
		return err
	}
	return applyCatalogSequences(schemas, rows)
}

func scanCatalogSequence(rows pgx.Rows) (catalogSequenceRow, error) {
	var row catalogSequenceRow
	if err := rows.Scan(
		&row.Schema, &row.Name, &row.Comment, &row.DataType,
		&row.Start, &row.Increment, &row.MinValue, &row.MaxValue, &row.Cache, &row.Cycle,
		&row.OwnerSchema, &row.OwnerTable, &row.OwnerColumn,
	); err != nil {
		return row, err
	}
	return row, nil
}

func applyCatalogSequences(schemas []relational.Schema, rows []catalogSequenceRow) error {
	schemaIndexes := make(map[string]int, len(schemas))
	for index, schema := range schemas {
		schemaIndexes[schema.Name] = index
	}
	tables := catalogTablesByName(schemas)
	for _, row := range rows {
		schemaIndex, ok := schemaIndexes[row.Schema]
		if !ok {
			return fmt.Errorf("sequence %q references unknown schema %q", row.Name, row.Schema)
		}
		sequence := relational.Sequence{
			Schema: row.Schema, Name: row.Name, Comment: row.Comment, DataType: row.DataType,
			Start: int64Pointer(row.Start), Increment: int64Pointer(row.Increment),
			MinValue: int64Pointer(row.MinValue), MaxValue: int64Pointer(row.MaxValue),
			Cache: int64Pointer(row.Cache), Cycle: row.Cycle,
		}
		if row.OwnerTable != "" {
			table, ok := tables[catalogTableKey{schema: row.OwnerSchema, name: row.OwnerTable}]
			if !ok {
				return fmt.Errorf(
					"sequence %q references unknown owned_by table %s.%s",
					row.Name, row.OwnerSchema, row.OwnerTable,
				)
			}
			column := findCatalogColumn(table, row.OwnerColumn)
			if column == nil {
				return fmt.Errorf(
					"sequence %q references unknown owned_by column %q", row.Name, row.OwnerColumn,
				)
			}
			if column.Identity != nil || column.Serial != "" {
				continue
			}
			sequence.OwnedBy = &relational.SequenceOwner{
				Schema: row.OwnerSchema, Table: row.OwnerTable, Column: row.OwnerColumn,
			}
		}
		schemas[schemaIndex].Sequences = append(schemas[schemaIndex].Sequences, sequence)
	}
	return nil
}

func findCatalogColumn(table *relational.Table, name string) *relational.Column {
	for index := range table.Columns {
		if table.Columns[index].Name == name {
			return &table.Columns[index]
		}
	}
	return nil
}

func int64Pointer(value int64) *int64 {
	return &value
}

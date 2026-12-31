package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/jackc/pgx/v5"
)

//go:embed queries/enums.sql
var catalogEnumsQuery string

type catalogEnumRow struct {
	Schema  string
	Name    string
	Comment string
	Values  []string
}

func inspectEnums(
	ctx context.Context, session catalogSession, schemas []relational.Schema,
) error {
	rows, err := queryCatalogRows(ctx, session, "enums", catalogEnumsQuery, scanCatalogEnum)
	if err != nil {
		return err
	}
	return applyCatalogEnums(schemas, rows)
}

func scanCatalogEnum(rows pgx.Rows) (catalogEnumRow, error) {
	var row catalogEnumRow
	if err := rows.Scan(&row.Schema, &row.Name, &row.Comment, &row.Values); err != nil {
		return row, err
	}
	return row, nil
}

func applyCatalogEnums(schemas []relational.Schema, rows []catalogEnumRow) error {
	schemaIndexes := make(map[string]int, len(schemas))
	for index, schema := range schemas {
		schemaIndexes[schema.Name] = index
	}
	for _, row := range rows {
		index, ok := schemaIndexes[row.Schema]
		if !ok {
			return fmt.Errorf("enum %q references unknown schema %q", row.Name, row.Schema)
		}
		schemas[index].EnumTypes = append(schemas[index].EnumTypes, relational.EnumType{
			Schema: row.Schema, Name: row.Name, Values: row.Values, Comment: row.Comment,
		})
	}
	return nil
}

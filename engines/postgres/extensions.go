package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/jackc/pgx/v5"
)

//go:embed queries/extensions.sql
var catalogExtensionsQuery string

type catalogExtensionRow struct {
	Schema  string
	Name    string
	Version string
	Comment string
}

func inspectExtensions(
	ctx context.Context, session catalogSession, schemas []relational.Schema,
) error {
	rows, err := queryCatalogRows(ctx, session, "extensions", catalogExtensionsQuery, scanCatalogExtension)
	if err != nil {
		return err
	}
	return applyCatalogExtensions(schemas, rows)
}

func scanCatalogExtension(rows pgx.Rows) (catalogExtensionRow, error) {
	var row catalogExtensionRow
	if err := rows.Scan(&row.Schema, &row.Name, &row.Version, &row.Comment); err != nil {
		return row, err
	}
	return row, nil
}

func applyCatalogExtensions(schemas []relational.Schema, rows []catalogExtensionRow) error {
	schemaIndexes := make(map[string]int, len(schemas))
	for index, schema := range schemas {
		schemaIndexes[schema.Name] = index
	}
	for _, row := range rows {
		schemaIndex, ok := schemaIndexes[row.Schema]
		if !ok {
			return fmt.Errorf("extension %q references unknown schema %q", row.Name, row.Schema)
		}
		schemas[schemaIndex].Extensions = append(schemas[schemaIndex].Extensions, relational.Extension{
			Schema: row.Schema, Name: row.Name, Version: row.Version, Comment: row.Comment,
		})
	}
	return nil
}

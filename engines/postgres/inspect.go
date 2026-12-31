package postgres

import (
	"context"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
)

// Inspector reads PostgreSQL catalog state through a read-only session.
type Inspector struct{}

var _ engine.Inspector = Inspector{}

// Inspect opens a read-only catalog session and inspects the target database.
func (Inspector) Inspect(ctx context.Context, request engine.InspectRequest) (schema.Database, error) {
	var database schema.Database
	err := withCatalogSession(ctx, request.URL, func(session catalogSession) error {
		return inspectCatalog(ctx, session, &database)
	})
	if err != nil {
		return schema.Database{}, err
	}
	return database, nil
}

func inspectCatalog(ctx context.Context, session catalogSession, database *schema.Database) error {
	if err := inspectUnsupported(ctx, session); err != nil {
		return err
	}
	schemas, err := inspectCoreCatalog(ctx, session)
	if err != nil {
		return err
	}
	if err := inspectConstraints(ctx, session, schemas); err != nil {
		return err
	}
	if err := inspectIndexes(ctx, session, schemas); err != nil {
		return err
	}
	if err := inspectEnums(ctx, session, schemas); err != nil {
		return err
	}
	if err := inspectSequences(ctx, session, schemas); err != nil {
		return err
	}
	if err := inspectExtensions(ctx, session, schemas); err != nil {
		return err
	}
	for _, value := range schemas {
		address, err := schema.NewAddress("schema", value.Name)
		if err != nil {
			return fmt.Errorf("inspect schema %q: %w", value.Name, err)
		}
		if err := database.AddSchema(newObject(address, value, hcl.Range{})); err != nil {
			return fmt.Errorf("inspect schema %q: %w", value.Name, err)
		}
	}
	return nil
}

// SchemasFromDatabase extracts inspected relational schema values for
// canonical HCL rendering.
func SchemasFromDatabase(database schema.Database) ([]relational.Schema, error) {
	schemas := make([]relational.Schema, 0, len(database.Schemas))
	for _, raw := range database.Schemas {
		object, ok := raw.(Object)
		if !ok {
			return nil, fmt.Errorf("unsupported schema object %T", raw)
		}
		value, ok := object.Value.(relational.Schema)
		if !ok {
			return nil, fmt.Errorf("unsupported schema value %T", object.Value)
		}
		schemas = append(schemas, value)
	}
	return schemas, nil
}

package postgres

import (
	"context"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/geo-gaussian/bering/pkg/schema"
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

// inspectCatalog is populated by the catalog inspection tasks.
func inspectCatalog(context.Context, catalogSession, *schema.Database) error {
	return nil
}

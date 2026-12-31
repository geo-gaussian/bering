package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/jackc/pgx/v5"
)

func TestInspectorInspectLifecycle(t *testing.T) {
	transaction := &fakeCatalogTransaction{}
	connection := &fakeCatalogConnection{transaction: transaction}
	installConnectHook(t, func(
		context.Context, *pgx.ConnConfig,
	) (catalogConnection, error) {
		return connection, nil
	})
	database, err := (Inspector{}).Inspect(context.Background(), engine.InspectRequest{
		URL: "postgres://user:secret@localhost/app",
	})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if len(database.Schemas) != 0 {
		t.Fatalf("Inspect() schemas = %#v, want empty before catalog tasks", database.Schemas)
	}
	if connection.beginCallCount != 1 || transaction.rollbackCallCount != 1 || connection.closeCallCount != 1 {
		t.Fatalf(
			"BeginTx=%d Rollback=%d Close=%d",
			connection.beginCallCount, transaction.rollbackCallCount, connection.closeCallCount,
		)
	}
}

func TestInspectorInspectErrors(t *testing.T) {
	_, err := (Inspector{}).Inspect(
		context.Background(), engine.InspectRequest{URL: "mysql://host/db"},
	)
	if !errors.Is(err, ErrInvalidConnectionURL) {
		t.Fatalf("Inspect(invalid URL) error = %v, want ErrInvalidConnectionURL", err)
	}
	installConnectHook(t, func(
		context.Context, *pgx.ConnConfig,
	) (catalogConnection, error) {
		return nil, errors.New("connect failed postgres://user:secret@host/db")
	})
	if _, err := (Inspector{}).Inspect(context.Background(), engine.InspectRequest{
		URL: "postgres://user:secret@host/db",
	}); err == nil {
		t.Fatal("Inspect(connect failure) error = nil, want error")
	}
}

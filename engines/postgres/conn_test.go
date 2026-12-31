package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

type fakeCatalogTransaction struct {
	pgx.Tx
	rollbackErr       error
	rollbackContext   error
	rollbackCallCount int
}

func (f *fakeCatalogTransaction) Rollback(ctx context.Context) error {
	f.rollbackCallCount++
	f.rollbackContext = ctx.Err()
	return f.rollbackErr
}

type fakeCatalogConnection struct {
	transaction     pgx.Tx
	beginErr        error
	closeErr        error
	beginOptions    pgx.TxOptions
	beginCallCount  int
	closeCallCount  int
	closeContextErr error
}

func (f *fakeCatalogTransaction) Query(
	context.Context, string, ...any,
) (pgx.Rows, error) {
	return &fakeRows{}, nil
}

func (f *fakeCatalogConnection) BeginTx(
	_ context.Context, options pgx.TxOptions,
) (pgx.Tx, error) {
	f.beginCallCount++
	f.beginOptions = options
	if f.beginErr != nil {
		return nil, f.beginErr
	}
	return f.transaction, nil
}

func (f *fakeCatalogConnection) Close(ctx context.Context) error {
	f.closeCallCount++
	f.closeContextErr = ctx.Err()
	return f.closeErr
}

func installConnectHook(
	t *testing.T, connect func(context.Context, *pgx.ConnConfig) (catalogConnection, error),
) {
	t.Helper()
	original := connectCatalog
	connectCatalog = connect
	t.Cleanup(func() {
		connectCatalog = original
	})
}

func TestConnectionConfig(t *testing.T) {
	config, err := connectionConfig("postgres://user:secret@localhost:5432/app?sslmode=disable")
	if err != nil {
		t.Fatalf("connectionConfig() error = %v", err)
	}
	if config.Host != "localhost" || config.User != "user" || config.Database != "app" {
		t.Fatalf("connectionConfig() = host %q user %q database %q", config.Host, config.User, config.Database)
	}
	if config.RuntimeParams["default_transaction_read_only"] != "on" ||
		config.RuntimeParams["search_path"] != "pg_catalog, public" {
		t.Fatalf("RuntimeParams = %#v, want read-only catalog session", config.RuntimeParams)
	}
	if _, err := connectionConfig("postgresql://user@localhost/app"); err != nil {
		t.Fatalf("connectionConfig(postgresql) error = %v", err)
	}
	if _, err := connectionConfig("POSTGRES://user@localhost/app"); err != nil {
		t.Fatalf("connectionConfig(POSTGRES) error = %v", err)
	}

	invalid := []string{
		"",
		"   ",
		"mysql://user:secret@localhost/app",
		"not-a-url",
		"://bad",
		"postgres://user:secret@localhost/%zz",
		"postgres://user:secret@localhost:badport/app",
		"postgres://user:secret@localhost:99999/app",
		"postgres://user:secret@localhost/app?sslmode=bogus&password=hidden",
	}
	for _, connectionURL := range invalid {
		t.Run(connectionURL, func(t *testing.T) {
			_, err := connectionConfig(connectionURL)
			if !errors.Is(err, ErrInvalidConnectionURL) {
				t.Fatalf("connectionConfig(%q) error = %v, want ErrInvalidConnectionURL", connectionURL, err)
			}
			if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "hidden") {
				t.Fatalf("connectionConfig(%q) leaked secret: %v", connectionURL, err)
			}
		})
	}
}

func TestConfigureReadOnlyHandlesNilRuntimeParams(t *testing.T) {
	config := &pgx.ConnConfig{}
	configureReadOnly(config)
	if config.RuntimeParams["default_transaction_read_only"] != "on" ||
		config.RuntimeParams["search_path"] != "pg_catalog, public" {
		t.Fatalf("RuntimeParams = %#v", config.RuntimeParams)
	}
}

func TestConnectPostgresHonoursCancelledContext(t *testing.T) {
	config, err := connectionConfig("postgres://127.0.0.1:1/app")
	if err != nil {
		t.Fatalf("connectionConfig() error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := connectPostgres(ctx, config); err == nil {
		t.Fatal("connectPostgres() error = nil, want cancelled context error")
	}
}

func TestWithCatalogSessionLifecycle(t *testing.T) {
	transaction := &fakeCatalogTransaction{}
	connection := &fakeCatalogConnection{transaction: transaction}
	var capturedConfig *pgx.ConnConfig
	installConnectHook(t, func(
		_ context.Context, config *pgx.ConnConfig,
	) (catalogConnection, error) {
		capturedConfig = config
		return connection, nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var capturedSession catalogSession
	err := withCatalogSession(ctx, "postgres://user:secret@localhost/app", func(session catalogSession) error {
		capturedSession = session
		return nil
	})
	if err != nil {
		t.Fatalf("withCatalogSession() error = %v", err)
	}
	if capturedConfig == nil ||
		capturedConfig.RuntimeParams["default_transaction_read_only"] != "on" ||
		capturedConfig.RuntimeParams["search_path"] != "pg_catalog, public" {
		t.Fatalf("captured config = %#v", capturedConfig)
	}
	if capturedSession != transaction {
		t.Fatalf("captured session = %#v, want transaction", capturedSession)
	}
	if connection.beginCallCount != 1 || connection.beginOptions.AccessMode != pgx.ReadOnly {
		t.Fatalf("BeginTx calls=%d options=%#v", connection.beginCallCount, connection.beginOptions)
	}
	if transaction.rollbackCallCount != 1 || transaction.rollbackContext != nil {
		t.Fatalf("Rollback calls=%d context err=%v", transaction.rollbackCallCount, transaction.rollbackContext)
	}
	if connection.closeCallCount != 1 || connection.closeContextErr != nil {
		t.Fatalf("Close calls=%d context err=%v", connection.closeCallCount, connection.closeContextErr)
	}
}

func TestWithCatalogSessionConnectErrorsRedactSecrets(t *testing.T) {
	installConnectHook(t, func(
		context.Context, *pgx.ConnConfig,
	) (catalogConnection, error) {
		return nil, errors.New("failed postgres://user:supersecret@db.example/app?password=hidden")
	})
	err := withCatalogSession(
		context.Background(), "postgres://user:supersecret@db.example/app",
		func(catalogSession) error {
			t.Fatal("run callback must not execute after connect failure")
			return nil
		},
	)
	if err == nil || !strings.Contains(err.Error(), "connect to PostgreSQL") {
		t.Fatalf("withCatalogSession() error = %v", err)
	}
	for _, secret := range []string{"supersecret", "hidden"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("withCatalogSession() error leaked %q: %v", secret, err)
		}
	}
	if !strings.Contains(err.Error(), "<redacted>") {
		t.Fatalf("withCatalogSession() error missing redaction marker: %v", err)
	}
}

func TestWithCatalogSessionInvalidURLSkipsConnect(t *testing.T) {
	called := false
	installConnectHook(t, func(
		context.Context, *pgx.ConnConfig,
	) (catalogConnection, error) {
		called = true
		return nil, nil
	})
	err := withCatalogSession(context.Background(), "mysql://user:secret@localhost/app", func(catalogSession) error {
		t.Fatal("run callback must not execute for invalid URL")
		return nil
	})
	if !errors.Is(err, ErrInvalidConnectionURL) || called {
		t.Fatalf("withCatalogSession() error = %v, connect called = %v", err, called)
	}
}

func TestWithCatalogSessionBeginFailureClosesConnection(t *testing.T) {
	connection := &fakeCatalogConnection{
		beginErr: errors.New("begin failed for postgres://user:supersecret@host/db"),
	}
	installConnectHook(t, func(
		context.Context, *pgx.ConnConfig,
	) (catalogConnection, error) {
		return connection, nil
	})
	err := withCatalogSession(context.Background(), "postgres://user:supersecret@host/db", func(catalogSession) error {
		t.Fatal("run callback must not execute after begin failure")
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "start read-only catalog session") {
		t.Fatalf("withCatalogSession() error = %v", err)
	}
	if strings.Contains(err.Error(), "supersecret") || !strings.Contains(err.Error(), "<redacted>") {
		t.Fatalf("withCatalogSession() error was not redacted: %v", err)
	}
	if connection.closeCallCount != 1 || connection.beginCallCount != 1 {
		t.Fatalf("BeginTx calls=%d Close calls=%d", connection.beginCallCount, connection.closeCallCount)
	}
}

func TestWithCatalogSessionRunAndCleanupErrors(t *testing.T) {
	runErr := errors.New("catalog query failed")
	transaction := &fakeCatalogTransaction{rollbackErr: errors.New("rollback failed password=hidden")}
	connection := &fakeCatalogConnection{transaction: transaction, closeErr: errors.New("close failed token=secret")}
	installConnectHook(t, func(
		context.Context, *pgx.ConnConfig,
	) (catalogConnection, error) {
		return connection, nil
	})
	err := withCatalogSession(context.Background(), "postgres://user:pass@localhost/db", func(catalogSession) error {
		return runErr
	})
	if !errors.Is(err, runErr) {
		t.Fatalf("withCatalogSession() error = %v, want run error", err)
	}
	if transaction.rollbackCallCount != 1 || connection.closeCallCount != 1 {
		t.Fatalf("Rollback calls=%d Close calls=%d", transaction.rollbackCallCount, connection.closeCallCount)
	}
}

func TestWithCatalogSessionCleanupErrors(t *testing.T) {
	cases := []struct {
		name          string
		rollbackErr   error
		closeErr      error
		wantOperation string
		secret        string
	}{
		{
			name:          "rollback",
			rollbackErr:   errors.New("rollback failed password=hidden"),
			closeErr:      errors.New("close failed token=secret"),
			wantOperation: "close read-only catalog session",
			secret:        "hidden",
		},
		{
			name:          "close",
			closeErr:      errors.New("close failed token=secret"),
			wantOperation: "close PostgreSQL connection",
			secret:        "secret",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			transaction := &fakeCatalogTransaction{rollbackErr: testCase.rollbackErr}
			connection := &fakeCatalogConnection{transaction: transaction, closeErr: testCase.closeErr}
			installConnectHook(t, func(
				context.Context, *pgx.ConnConfig,
			) (catalogConnection, error) {
				return connection, nil
			})
			err := withCatalogSession(context.Background(), "postgres://user:pass@localhost/db", func(catalogSession) error {
				return nil
			})
			if err == nil || !strings.Contains(err.Error(), testCase.wantOperation) {
				t.Fatalf("withCatalogSession() error = %v", err)
			}
			if strings.Contains(err.Error(), testCase.secret) || !strings.Contains(err.Error(), "<redacted>") {
				t.Fatalf("withCatalogSession() error was not redacted: %v", err)
			}
			if transaction.rollbackCallCount != 1 || connection.closeCallCount != 1 {
				t.Fatalf("Rollback calls=%d Close calls=%d", transaction.rollbackCallCount, connection.closeCallCount)
			}
		})
	}
}

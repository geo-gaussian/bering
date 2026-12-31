package postgres

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/geo-gaussian/bering/pkg/redact"
	"github.com/jackc/pgx/v5"
)

// ErrInvalidConnectionURL reports a missing, malformed or unsupported
// PostgreSQL connection URL.
var ErrInvalidConnectionURL = errors.New("invalid PostgreSQL connection URL")

// catalogSession is the read-only query surface available to catalog readers.
type catalogSession interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type catalogConnection interface {
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
	Close(ctx context.Context) error
}

const catalogSearchPath = "pg_catalog, public"

var connectCatalog = connectPostgres

func connectPostgres(ctx context.Context, config *pgx.ConnConfig) (catalogConnection, error) {
	return pgx.ConnectConfig(ctx, config)
}

func connectionConfig(connectionURL string) (*pgx.ConnConfig, error) {
	if strings.TrimSpace(connectionURL) == "" {
		return nil, fmt.Errorf("%w: connection URL is required", ErrInvalidConnectionURL)
	}
	parsed, err := url.Parse(connectionURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidConnectionURL, redact.Text(err.Error()))
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "postgres" && scheme != "postgresql" {
		return nil, fmt.Errorf(
			"%w: unsupported URL scheme %q; expected postgres or postgresql",
			ErrInvalidConnectionURL, parsed.Scheme,
		)
	}
	normalised := connectionURL
	if prefix, rest, ok := strings.Cut(connectionURL, "://"); ok {
		normalised = strings.ToLower(prefix) + "://" + rest
	}
	config, err := pgx.ParseConfig(normalised)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidConnectionURL, redact.Text(err.Error()))
	}
	configureReadOnly(config)
	return config, nil
}

func configureReadOnly(config *pgx.ConnConfig) {
	if config.RuntimeParams == nil {
		config.RuntimeParams = make(map[string]string)
	}
	config.RuntimeParams["default_transaction_read_only"] = "on"
	config.RuntimeParams["search_path"] = catalogSearchPath
}

func withCatalogSession(
	ctx context.Context, connectionURL string, run func(catalogSession) error,
) (err error) {
	config, err := connectionConfig(connectionURL)
	if err != nil {
		return err
	}
	connection, err := connectCatalog(ctx, config)
	if err != nil {
		return redactedConnectionError("connect to PostgreSQL", err)
	}
	defer func() {
		closeErr := connection.Close(context.WithoutCancel(ctx))
		if err == nil && closeErr != nil {
			err = redactedConnectionError("close PostgreSQL connection", closeErr)
		}
	}()
	transaction, err := connection.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return redactedConnectionError("start read-only catalog session", err)
	}
	defer func() {
		rollbackErr := transaction.Rollback(context.WithoutCancel(ctx))
		if err == nil && rollbackErr != nil {
			err = redactedConnectionError("close read-only catalog session", rollbackErr)
		}
	}()
	err = run(transaction)
	return err
}

func redactedConnectionError(operation string, err error) error {
	return fmt.Errorf("%s: %s", operation, redact.Text(err.Error()))
}

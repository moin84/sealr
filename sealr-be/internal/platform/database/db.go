package database

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotConfigured is returned when no connection string was provided.
var ErrNotConfigured = errors.New("database connection string is not configured")

const defaultConnectTimeout = 10 * time.Second

// Querier is the query surface shared by the pool and transactions.
// Repositories depend on this, never on a concrete pgx type.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// DB is a lazily-initialised connection pool. Constructing it never touches
// the network, so commands that need no database can run without one.
type DB struct {
	url string

	once sync.Once
	pool *pgxpool.Pool
	err  error
}

// New returns a DB for the given connection string.
func New(url string) *DB { return &DB{url: url} }

func (d *DB) connect() (*pgxpool.Pool, error) {
	d.once.Do(func() {
		if d.url == "" {
			d.err = ErrNotConfigured
			return
		}
		cfg, err := pgxpool.ParseConfig(d.url)
		if err != nil {
			// The parse error echoes the input, password included.
			d.err = errors.New("database connection string is not a valid Postgres URL")
			return
		}
		if cfg.ConnConfig.ConnectTimeout == 0 {
			cfg.ConnConfig.ConnectTimeout = defaultConnectTimeout
		}
		pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
		if err != nil {
			d.err = fmt.Errorf("create connection pool: %w", err)
			return
		}
		d.pool = pool
	})
	return d.pool, d.err
}

// Ping verifies connectivity.
func (d *DB) Ping(ctx context.Context) error {
	pool, err := d.connect()
	if err != nil {
		return err
	}
	if err := pool.Ping(ctx); err != nil {
		// pgx connect errors name host, user and database, never the password.
		return fmt.Errorf("connect to database: %w", err)
	}
	return nil
}

// Querier returns the transaction bound to ctx, or the pool if there is none.
func (d *DB) Querier(ctx context.Context) (Querier, error) {
	if tx, ok := txFrom(ctx); ok {
		return tx, nil
	}
	return d.connect()
}

// Close releases all connections. It is safe to call if never connected.
func (d *DB) Close() {
	if d.pool != nil {
		d.pool.Close()
	}
}

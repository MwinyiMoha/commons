package pgclient

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mwinyimoha/commons/pkg/errors"
)

type dbPool interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Close()
	Ping(ctx context.Context) error
}

// Client wraps the pgxpool connection lifecycle and infrastructure concerns.
type Client struct {
	pool    dbPool
	timeout time.Duration
}

// NewClient initializes a production-ready connection pool with a ping check.
func NewClient(databaseURL string, defaultTimeout time.Duration) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, errors.WrapError(err, errors.InvalidArgument, "failed to parse database url")
	}

	// Safe production-grade pool behaviors
	config.MaxConns = 25
	config.MinConns = 2
	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, errors.WrapError(err, errors.Internal, "failed to create pool")
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.WrapError(err, errors.Internal, "failed to ping database")
	}

	return &Client{
		pool:    pool,
		timeout: defaultTimeout,
	}, nil
}

// ExecTransaction isolates transaction routing logic. It guarantees standard rollback/commit blocks.
func (c *Client) ExecTransaction(ctx context.Context, fn func(tx pgx.Tx) error) error {
	pgTx, err := c.pool.Begin(ctx)
	if err != nil {
		return errors.WrapError(err, errors.Internal, "failed to begin transaction")
	}

	defer func() {
		if err := recover(); err != nil {
			_ = pgTx.Rollback(ctx)
			panic(err)
		}
	}()

	if err := fn(pgTx); err != nil {
		_ = pgTx.Rollback(ctx)
		return err
	}

	if err := pgTx.Commit(ctx); err != nil {
		return errors.WrapError(err, errors.Internal, "failed to commit transaction")
	}

	return nil
}

// GetPool extracts the underlying concrete *pgxpool.Pool from the DBPool interface.
// This is required for third-party libraries like River that require the concrete type.
// It returns nil if the underlying type is not a *pgxpool.Pool (e.g., during testing with mocks).
func (c *Client) GetPool() *pgxpool.Pool {
	if pool, ok := c.pool.(*pgxpool.Pool); ok {
		return pool
	}
	return nil
}

// ParseID handles mapping strings to pgtype.UUID strictly and safely.
func (c *Client) ParseID(id string) (pgtype.UUID, error) {
	var uid pgtype.UUID
	if err := uid.Scan(id); err != nil {
		return pgtype.UUID{}, errors.WrapError(err, errors.InvalidArgument, "failed to parse string to uuid")
	}
	return uid, nil
}

// Close tears down the connection pool safely.
func (c *Client) Close() {
	if c.pool != nil {
		c.pool.Close()
	}
}

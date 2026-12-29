// Package pg connects the exercise apps to their Postgres (exercises 2.7, 2.8).
package pg

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	attemptTimeout = 5 * time.Second
	retryDelay     = 2 * time.Second
)

// Connect opens a pool configured by the standard PG* env variables, all of
// them required, and runs schema, which must be safe to run on every start.
// The database may start after the app, so it retries until ctx is done.
func Connect(ctx context.Context, schema string) (*pgxpool.Pool, error) {
	for _, key := range []string{"PGHOST", "PGPORT", "PGUSER", "PGPASSWORD", "PGDATABASE"} {
		if os.Getenv(key) == "" {
			return nil, fmt.Errorf("env variable %s is not set", key)
		}
	}
	pool, err := pgxpool.New(ctx, "") // reads the PG* variables
	if err != nil {
		return nil, err
	}
	for {
		err := setup(ctx, pool, schema)
		if err == nil {
			return pool, nil
		}
		log.Printf("Waiting for the database: %v", err)
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, ctx.Err()
		case <-time.After(retryDelay):
		}
	}
}

func setup(ctx context.Context, pool *pgxpool.Pool, schema string) error {
	ctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()
	_, err := pool.Exec(ctx, schema)
	return err
}

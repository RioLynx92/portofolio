// Package database opens the connection to PostgreSQL.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect creates a connection pool and checks that the database answers.
//
// A pool is a set of open connections that Go keeps and reuses.
// Opening a new connection for every request would be slow, so each
// request borrows one from the pool and gives it back when it's done.
// The *pgxpool.Pool is safe to share across the whole app.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	// pgxpool.New only checks the URL and sets up the pool.
	// It doesn't actually connect yet: connections are opened lazily.
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("creating pool: %w", err)
	}

	// So we Ping once now, to find out at startup (not at the first
	// request) if the database is unreachable or the password is wrong.
	// The timeout stops us from waiting forever if the DB doesn't respond.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	return pool, nil
}

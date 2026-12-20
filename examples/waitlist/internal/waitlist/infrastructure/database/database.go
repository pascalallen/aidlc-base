package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/lib/pq"
)

const (
	MaxOpenConnections = 20
	attemptTimeout     = 3 * time.Second
)

func Connect(ctx context.Context, databaseURL string, logger *slog.Logger, window, interval time.Duration) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(MaxOpenConnections)

	deadline := time.Now().Add(window)
	for attempt := 1; ; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		pingErr := db.PingContext(attemptCtx)
		cancel()
		if pingErr == nil {
			return db, nil
		}
		if ctx.Err() != nil {
			_ = db.Close()
			return nil, fmt.Errorf("database not reachable: %w", ctx.Err())
		}
		if !time.Now().Before(deadline) {
			_ = db.Close()
			return nil, fmt.Errorf("database not reachable after %s", window)
		}
		logger.Warn("waiting for the database", "attempt", attempt)
		select {
		case <-ctx.Done():
			_ = db.Close()
			return nil, fmt.Errorf("database not reachable: %w", ctx.Err())
		case <-time.After(interval):
		}
	}
}

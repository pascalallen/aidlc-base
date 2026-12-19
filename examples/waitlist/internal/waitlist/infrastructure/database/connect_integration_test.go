//go:build integration

package database_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
)

func TestConnectToADatabase(t *testing.T) {
	t.Run("returns a pool capped at 20 open connections", func(t *testing.T) {
		_, databaseURL := newDatabase(t)

		db, err := database.Connect(context.Background(), databaseURL, slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)), 5*time.Second, 100*time.Millisecond)

		require.NoError(t, err)
		defer db.Close()
		assert.Equal(t, 20, db.Stats().MaxOpenConnections)
		assert.NoError(t, db.Ping())
	})

	t.Run("makes the 21st simultaneous request wait for a connection", func(t *testing.T) {
		_, databaseURL := newDatabase(t)
		db, err := database.Connect(context.Background(), databaseURL, slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)), 5*time.Second, 100*time.Millisecond)
		require.NoError(t, err)
		defer db.Close()
		held := make([]interface{ Close() error }, 0, 20)
		for i := 0; i < 20; i++ {
			conn, connErr := db.Conn(context.Background())
			require.NoError(t, connErr)
			held = append(held, conn)
		}
		defer func() {
			for _, conn := range held {
				_ = conn.Close()
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		started := time.Now()

		_, err = db.Conn(ctx)

		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.GreaterOrEqual(t, time.Since(started), 250*time.Millisecond)
	})
}

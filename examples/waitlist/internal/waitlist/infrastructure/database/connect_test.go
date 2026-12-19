package database_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
)

func closedPortURL(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())
	return fmt.Sprintf("postgres://waitlist@127.0.0.1:%d/waitlist?sslmode=disable", port)
}

func TestConnectWithoutADatabase(t *testing.T) {
	t.Run("retries until its window passes and then fails with an error", func(t *testing.T) {
		logs := &bytes.Buffer{}
		started := time.Now()

		db, err := database.Connect(context.Background(), closedPortURL(t), slog.New(slog.NewJSONHandler(logs, nil)), 700*time.Millisecond, 100*time.Millisecond)

		require.Error(t, err)
		assert.Nil(t, db)
		assert.GreaterOrEqual(t, time.Since(started), 700*time.Millisecond)
		assert.Contains(t, err.Error(), "not reachable")
		assert.Contains(t, logs.String(), "waiting for the database")
	})

	t.Run("stops retrying when its context is cancelled", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		started := time.Now()

		_, err := database.Connect(ctx, closedPortURL(t), slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)), time.Minute, 50*time.Millisecond)

		require.Error(t, err)
		assert.Less(t, time.Since(started), 5*time.Second)
	})

	t.Run("never writes the connection string to its log", func(t *testing.T) {
		logs := &bytes.Buffer{}
		url := closedPortURL(t)

		_, _ = database.Connect(context.Background(), url, slog.New(slog.NewJSONHandler(logs, nil)), 300*time.Millisecond, 100*time.Millisecond)

		assert.NotContains(t, logs.String(), url)
		assert.NotContains(t, logs.String(), "127.0.0.1")
	})
}

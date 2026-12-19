package http_test

import (
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	infrahttp "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/http"
)

func TestServerReadHeaderTimeout(t *testing.T) {
	t.Run("closes a connection that does not finish its headers within about 5 seconds", func(t *testing.T) {
		server := infrahttp.NewServer("127.0.0.1:0", &fakeCommandBus{}, &fakeQueryBus{}, slog.New(slog.DiscardHandler))
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		go func() { _ = server.Serve(listener) }()
		t.Cleanup(func() { _ = listener.Close() })

		conn, err := net.Dial("tcp", listener.Addr().String())
		require.NoError(t, err)
		defer conn.Close()
		_, err = conn.Write([]byte("GET /waitlists/x HTTP/1.1\r\nHost: localhost\r\n"))
		require.NoError(t, err)

		started := time.Now()
		require.NoError(t, conn.SetReadDeadline(started.Add(8*time.Second)))
		_, readErr := io.ReadAll(conn)
		elapsed := time.Since(started)

		assert.NoError(t, readErr)
		assert.GreaterOrEqual(t, elapsed, 4*time.Second)
		assert.Less(t, elapsed, 7*time.Second)
	})
}

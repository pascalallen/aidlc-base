package http_test

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
)

func logLines(logs string) []map[string]any {
	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(logs), "\n") {
		if raw == "" {
			continue
		}
		var line map[string]any
		_ = json.Unmarshal([]byte(raw), &line)
		lines = append(lines, line)
	}
	return lines
}

func TestRequestLog(t *testing.T) {
	t.Run("writes one JSON line per request with the method, route template, status and duration", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 2)
		a.logs.Reset()

		do(a.router, "GET", "/waitlists/"+waitlistID, "")

		lines := logLines(a.logs.String())
		require.Len(t, lines, 1)
		assert.Equal(t, "GET", lines[0]["method"])
		assert.Equal(t, "/waitlists/:id", lines[0]["route"])
		assert.EqualValues(t, 200, lines[0]["status"])
		assert.Contains(t, lines[0], "duration_ms")
	})

	t.Run("holds no query string, waitlist identity or email", func(t *testing.T) {
		a := newApp(t)
		waitlistID := a.createWaitlist(t, 2)
		a.join(t, waitlistID, "secret.person@example.com")
		do(a.router, "GET", "/waitlists/"+waitlistID+"/position?email="+url.QueryEscape("secret.person@example.com"), "")

		logs := a.logs.String()

		assert.NotContains(t, logs, "secret.person")
		assert.NotContains(t, logs, waitlistID)
		assert.NotContains(t, logs, "email=")
		assert.Contains(t, logs, "/waitlists/:id/position")
		assert.Contains(t, logs, "/waitlists/:id/entries")
	})

	t.Run("logs one line per request for a request that is refused", func(t *testing.T) {
		a := newApp(t)
		a.logs.Reset()

		do(a.router, "POST", "/waitlists", `{`)

		lines := logLines(a.logs.String())
		require.Len(t, lines, 1)
		assert.EqualValues(t, 422, lines[0]["status"])
	})
}

func TestRecover(t *testing.T) {
	t.Run("answers a panic with a JSend 500 and logs its type and the route without request data", func(t *testing.T) {
		bus := &fakeCommandBus{respond: func(context.Context, any) error { panic("boom: secret@example.com") }}
		router, logs := fakeRouter(bus, &fakeQueryBus{}, 5*time.Second)
		waitlistID := ulid.Make().String()

		recorder := do(router, "POST", "/waitlists/"+waitlistID+"/entries", `{"email":"secret@example.com"}`)

		assert.Equal(t, 500, recorder.Code)
		assert.Equal(t, map[string]any{"status": "error", "message": "internal error"}, decode(t, recorder))
		assert.Contains(t, logs.String(), "/waitlists/:id/entries")
		assert.Contains(t, logs.String(), "string")
		assert.NotContains(t, logs.String(), "secret@example.com")
		assert.NotContains(t, logs.String(), waitlistID)
	})

	t.Run("logs the panicked request with its 500 status", func(t *testing.T) {
		bus := &fakeCommandBus{respond: func(context.Context, any) error { panic("x") }}
		router, logs := fakeRouter(bus, &fakeQueryBus{}, 5*time.Second)

		do(router, "POST", "/waitlists/"+ulid.Make().String()+"/promotions", "")

		var statuses []any
		for _, line := range logLines(logs.String()) {
			if line["msg"] == "request" {
				statuses = append(statuses, line["status"])
			}
		}
		assert.Equal(t, []any{float64(500)}, statuses)
	})
}

func TestDeadlineAndBodyLimit(t *testing.T) {
	t.Run("gives every request a context with the configured deadline", func(t *testing.T) {
		bus := &fakeCommandBus{}
		router, _ := fakeRouter(bus, &fakeQueryBus{}, 5*time.Second)

		before := time.Now()
		do(router, "POST", "/waitlists/"+ulid.Make().String()+"/promotions", "")

		require.Len(t, bus.contexts, 1)
		deadline, ok := bus.contexts[0].Deadline()
		require.True(t, ok)
		assert.WithinDuration(t, before.Add(5*time.Second), deadline, time.Second)
	})

	t.Run("gives a query a context with the deadline too", func(t *testing.T) {
		var deadlineSet bool
		queries := &fakeQueryBus{respond: func(ctx context.Context, _ any) (any, error) {
			_, deadlineSet = ctx.Deadline()
			return query.WaitlistSummary{}, nil
		}}
		router, _ := fakeRouter(&fakeCommandBus{}, queries, 5*time.Second)

		do(router, "GET", "/waitlists/"+ulid.Make().String(), "")

		assert.True(t, deadlineSet)
	})

	t.Run("reads a body up to 1 MiB and refuses a larger one before a command is built", func(t *testing.T) {
		bus := &fakeCommandBus{}
		router, _ := fakeRouter(bus, &fakeQueryBus{}, 5*time.Second)
		large := `{"name":"a","capacity":2}` + strings.Repeat(" ", (1<<20)+10)

		recorder := do(router, "POST", "/waitlists", large)

		assert.Equal(t, 422, recorder.Code)
		assert.Empty(t, bus.commands)
	})
}

func TestRouter(t *testing.T) {
	t.Run("exposes exactly the five routes and no authentication middleware", func(t *testing.T) {
		router, _ := fakeRouter(&fakeCommandBus{}, &fakeQueryBus{}, 5*time.Second)

		var routes []string
		for _, route := range router.Routes() {
			routes = append(routes, route.Method+" "+route.Path)
			assert.NotContains(t, strings.ToLower(route.Handler), "auth")
		}

		assert.ElementsMatch(t, []string{
			"POST /waitlists",
			"POST /waitlists/:id/entries",
			"POST /waitlists/:id/promotions",
			"GET /waitlists/:id",
			"GET /waitlists/:id/position",
		}, routes)
	})

	t.Run("serves a request that carries no credential", func(t *testing.T) {
		a := newApp(t)

		recorder := do(a.router, "POST", "/waitlists", `{"name":"n","capacity":1}`)

		assert.Equal(t, 201, recorder.Code)
		assert.Empty(t, recorder.Header().Get("WWW-Authenticate"))
	})
}

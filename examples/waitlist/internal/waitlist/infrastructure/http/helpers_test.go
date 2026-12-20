package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/inmemory"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	infrahttp "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/http"
	infra "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging"
)

var instant = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

type app struct {
	router     *gin.Engine
	logs       *bytes.Buffer
	repository *inmemory.WaitlistRepository
}

func newApp(t *testing.T) *app {
	t.Helper()
	journal := inmemory.NewJournal()
	repository := inmemory.NewWaitlistRepository(journal)
	events := inmemory.NewEventDispatcher(journal)
	clock := &inmemory.FixedClock{Journal: journal, Instant: instant}

	commands := infra.NewSynchronousCommandBus()
	infra.RegisterCommand[command.CreateWaitlist](commands, command.CreateWaitlistHandler{Waitlists: repository, Events: events, Clock: clock})
	infra.RegisterCommand[command.JoinWaitlist](commands, command.JoinWaitlistHandler{Waitlists: repository, Events: events, Clock: clock})
	infra.RegisterCommand[command.PromoteNextEntry](commands, command.PromoteNextEntryHandler{Waitlists: repository, Events: events, Clock: clock})

	reader := inmemory.WaitlistReader{Waitlists: repository}
	queries := infra.NewSynchronousQueryBus()
	infra.RegisterQuery[query.ReadPosition, query.PositionResult](queries, query.ReadPositionHandler{Waitlists: reader})
	infra.RegisterQuery[query.ReadWaitlistSummary, query.WaitlistSummary](queries, query.ReadWaitlistSummaryHandler{Waitlists: reader})

	logs := &bytes.Buffer{}
	router := infrahttp.NewRouter(commands, queries, slog.New(slog.NewJSONHandler(logs, nil)), 5*time.Second)
	return &app{router: router, logs: logs, repository: repository}
}

type fakeCommandBus struct {
	mu       sync.Mutex
	commands []any
	contexts []context.Context
	respond  func(ctx context.Context, command any) error
}

func (b *fakeCommandBus) Dispatch(ctx context.Context, command any) error {
	b.mu.Lock()
	b.commands = append(b.commands, command)
	b.contexts = append(b.contexts, ctx)
	respond := b.respond
	b.mu.Unlock()
	if respond == nil {
		return nil
	}
	return respond(ctx, command)
}

type fakeQueryBus struct {
	mu      sync.Mutex
	queries []any
	respond func(ctx context.Context, query any) (any, error)
}

func (b *fakeQueryBus) Ask(ctx context.Context, query any) (any, error) {
	b.mu.Lock()
	b.queries = append(b.queries, query)
	respond := b.respond
	b.mu.Unlock()
	return respond(ctx, query)
}

func fakeRouter(commands *fakeCommandBus, queries *fakeQueryBus, timeout time.Duration) (*gin.Engine, *bytes.Buffer) {
	logs := &bytes.Buffer{}
	return infrahttp.NewRouter(commands, queries, slog.New(slog.NewJSONHandler(logs, nil)), timeout), logs
}

func do(router nethttp.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func decode(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var envelope map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope), recorder.Body.String())
	return envelope
}

func jsonBody(t *testing.T, fields map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(fields)
	require.NoError(t, err)
	return string(encoded)
}

func (a *app) createWaitlist(t *testing.T, capacity int) string {
	t.Helper()
	recorder := do(a.router, "POST", "/waitlists", jsonBody(t, map[string]any{"name": "Launch", "capacity": capacity}))
	require.Equal(t, 201, recorder.Code, recorder.Body.String())
	data := decode(t, recorder)["data"].(map[string]any)
	return data["id"].(string)
}

func (a *app) entryCount(t *testing.T, waitlistID string) int {
	t.Helper()
	recorder := do(a.router, "GET", "/waitlists/"+waitlistID, "")
	require.Equal(t, 200, recorder.Code, recorder.Body.String())
	data := decode(t, recorder)["data"].(map[string]any)
	return int(data["waitingCount"].(float64))
}

func (a *app) join(t *testing.T, waitlistID, email string) *httptest.ResponseRecorder {
	t.Helper()
	return do(a.router, "POST", "/waitlists/"+waitlistID+"/entries", jsonBody(t, map[string]any{"email": email}))
}

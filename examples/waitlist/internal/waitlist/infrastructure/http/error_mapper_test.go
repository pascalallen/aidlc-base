package http_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
	infra "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging"
)

func failingCommand(err error) *fakeCommandBus {
	return &fakeCommandBus{respond: func(context.Context, any) error { return err }}
}

func postJoin(t *testing.T, bus *fakeCommandBus, timeout time.Duration) (code int, envelope map[string]any, logs string) {
	t.Helper()
	router, buffer := fakeRouter(bus, &fakeQueryBus{}, timeout)
	recorder := do(router, "POST", "/waitlists/"+ulid.Make().String()+"/entries", `{"email":"secret@example.com"}`)
	return recorder.Code, decode(t, recorder), buffer.String()
}

func TestErrorMapperForCommands(t *testing.T) {
	t.Run("answers each typed refusal with its status and a fail envelope", func(t *testing.T) {
		cases := map[error]int{
			domain.ErrInvalidInput:    422,
			domain.ErrUnknownWaitlist: 404,
			domain.ErrRepeatedEmail:   409,
			domain.ErrFullWaitlist:    409,
			domain.ErrEmptyWaitlist:   409,
		}
		for refusal, want := range cases {
			code, envelope, _ := postJoin(t, failingCommand(fmt.Errorf("%w: detail", refusal)), 5*time.Second)

			assert.Equal(t, want, code, refusal.Error())
			assert.Equal(t, "fail", envelope["status"], refusal.Error())
		}
	})

	t.Run("answers a failed commit as 500 before any 503 rule, even when the driver reported a connection failure", func(t *testing.T) {
		for _, driverErr := range []error{&pq.Error{Code: "08006"}, io.EOF, context.DeadlineExceeded} {
			code, envelope, _ := postJoin(t, failingCommand(infra.CommitFailure{Err: driverErr}), 5*time.Second)

			assert.Equal(t, 500, code, driverErr.Error())
			assert.Equal(t, "error", envelope["status"])
			assert.Equal(t, "internal error", envelope["message"])
		}
	})

	t.Run("answers 503 for each class of failure to reach the database", func(t *testing.T) {
		refused := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
		dns := &net.DNSError{Err: "no such host", Name: "db", IsNotFound: true}
		for _, cause := range []error{
			refused, dns, driver.ErrBadConn, io.EOF, io.ErrUnexpectedEOF,
			&pq.Error{Code: "08006"}, &pq.Error{Code: "08001"},
			&pq.Error{Code: "57P01"}, &pq.Error{Code: "57P02"}, &pq.Error{Code: "57P03"},
		} {
			code, envelope, _ := postJoin(t, failingCommand(fmt.Errorf("load: %w", cause)), 5*time.Second)

			assert.Equal(t, 503, code, fmt.Sprintf("%T %v", cause, cause))
			assert.Equal(t, "error", envelope["status"])
		}
	})

	t.Run("answers 503 when the request deadline passed whatever the underlying error was", func(t *testing.T) {
		for _, underlying := range []error{&pq.Error{Code: "57014"}, errors.New("anything"), domain.ErrFullWaitlist, context.DeadlineExceeded} {
			bus := &fakeCommandBus{respond: func(ctx context.Context, _ any) error {
				<-ctx.Done()
				return underlying
			}}

			code, envelope, _ := postJoin(t, bus, 20*time.Millisecond)

			assert.Equal(t, 503, code, underlying.Error())
			assert.Equal(t, "error", envelope["status"])
		}
	})

	t.Run("answers 500 with the fixed message and no storage detail for a failure the design does not name", func(t *testing.T) {
		secret := `relation "entries" does not exist: SELECT id FROM entries WHERE email = 'secret@example.com'`

		code, envelope, _ := postJoin(t, failingCommand(errors.New(secret)), 5*time.Second)

		assert.Equal(t, 500, code)
		assert.Equal(t, map[string]any{"status": "error", "message": "internal error"}, envelope)
	})

	t.Run("logs an unnamed failure once with its detail and without request data", func(t *testing.T) {
		_, _, logs := postJoin(t, failingCommand(errors.New("disk on fire")), 5*time.Second)

		lines := strings.Split(strings.TrimSpace(logs), "\n")
		var errorLines []string
		for _, line := range lines {
			if strings.Contains(line, `"level":"ERROR"`) {
				errorLines = append(errorLines, line)
			}
		}
		require.Len(t, errorLines, 1)
		assert.Contains(t, errorLines[0], "disk on fire")
		assert.NotContains(t, logs, "secret@example.com")
	})

	t.Run("logs a driver error by its code and constraint only", func(t *testing.T) {
		violation := &pq.Error{Code: "23505", Constraint: "entries_pkey", Message: "duplicate key", Detail: "Key (email)=(secret@example.com) already exists."}

		code, envelope, logs := postJoin(t, failingCommand(violation), 5*time.Second)

		assert.Equal(t, 500, code)
		assert.Equal(t, "internal error", envelope["message"])
		assert.Contains(t, logs, "23505")
		assert.Contains(t, logs, "entries_pkey")
		assert.NotContains(t, logs, "secret@example.com")
		assert.NotContains(t, logs, "duplicate key")
	})

	t.Run("does not log a refusal as an error", func(t *testing.T) {
		_, _, logs := postJoin(t, failingCommand(domain.ErrFullWaitlist), 5*time.Second)

		assert.NotContains(t, logs, `"level":"ERROR"`)
	})
}

func TestErrorMapperForQueries(t *testing.T) {
	get := func(t *testing.T, respond func(ctx context.Context, q any) (any, error), timeout time.Duration) (int, map[string]any) {
		t.Helper()
		router, _ := fakeRouter(&fakeCommandBus{}, &fakeQueryBus{respond: respond}, timeout)
		recorder := do(router, "GET", "/waitlists/"+ulid.Make().String(), "")
		return recorder.Code, decode(t, recorder)
	}

	t.Run("answers 503 when a read passes the deadline", func(t *testing.T) {
		code, envelope := get(t, func(ctx context.Context, _ any) (any, error) {
			<-ctx.Done()
			return nil, &pq.Error{Code: "57014"}
		}, 20*time.Millisecond)

		assert.Equal(t, 503, code)
		assert.Equal(t, "error", envelope["status"])
	})

	t.Run("answers 503 when the database cannot be reached", func(t *testing.T) {
		code, _ := get(t, func(context.Context, any) (any, error) {
			return nil, &net.OpError{Op: "dial", Err: errors.New("connection refused")}
		}, 5*time.Second)

		assert.Equal(t, 503, code)
	})

	t.Run("answers 500 with the fixed message for an unnamed read failure", func(t *testing.T) {
		code, envelope := get(t, func(context.Context, any) (any, error) {
			return nil, errors.New(`column "name" does not exist`)
		}, 5*time.Second)

		assert.Equal(t, 500, code)
		assert.Equal(t, "internal error", envelope["message"])
	})

	t.Run("answers 404 for a position read that found no waiting entry", func(t *testing.T) {
		router, _ := fakeRouter(&fakeCommandBus{}, &fakeQueryBus{respond: func(context.Context, any) (any, error) {
			return query.PositionResult{}, query.ErrNoWaitingEntry
		}}, 5*time.Second)

		recorder := do(router, "GET", "/waitlists/"+ulid.Make().String()+"/position?email=a%40example.com", "")

		assert.Equal(t, 404, recorder.Code)
		assert.Equal(t, "fail", decode(t, recorder)["status"])
	})
}

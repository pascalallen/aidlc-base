package messaging_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
	infra "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging"
)

type txLog struct {
	mu    sync.Mutex
	steps []string
}

func (l *txLog) add(step string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.steps = append(l.steps, step)
}

func (l *txLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.steps...)
}

type fakeTx struct {
	database.Executor
	log       *txLog
	beginCtx  context.Context
	commitErr error
	committed bool
}

func (t *fakeTx) Commit() error {
	t.log.add("commit")
	if t.commitErr != nil {
		return t.commitErr
	}
	if err := t.beginCtx.Err(); err != nil {
		return err
	}
	t.committed = true
	return nil
}

func (t *fakeTx) Rollback() error {
	t.log.add("rollback")
	return nil
}

type fakeConn struct {
	log      *txLog
	tx       *fakeTx
	beginErr error
}

func (c *fakeConn) BeginTx(ctx context.Context, _ *sql.TxOptions) (database.Tx, error) {
	c.log.add("begin")
	if c.beginErr != nil {
		return nil, c.beginErr
	}
	c.tx.beginCtx = ctx
	return c.tx, nil
}

func (c *fakeConn) Close() error {
	c.log.add("close")
	return nil
}

type fakeBeginner struct {
	log     *txLog
	conn    *fakeConn
	connErr error
	connCtx context.Context
}

func (b *fakeBeginner) Conn(ctx context.Context) (database.Conn, error) {
	b.connCtx = ctx
	if b.connErr != nil {
		return nil, b.connErr
	}
	return b.conn, nil
}

type flushRecorder struct {
	events   []domain.Event
	ctxErrs  []error
	failWith error
}

func (r *flushRecorder) Dispatch(ctx context.Context, event domain.Event) error {
	r.events = append(r.events, event)
	r.ctxErrs = append(r.ctxErrs, ctx.Err())
	return r.failWith
}

type handlerFunc func(ctx context.Context, command any) error

func (f handlerFunc) Dispatch(ctx context.Context, command any) error { return f(ctx, command) }

type txFixture struct {
	log      *txLog
	tx       *fakeTx
	conn     *fakeConn
	beginner *fakeBeginner
	flush    *flushRecorder
	logs     *bytes.Buffer
	buffer   infra.BufferingEventDispatcher
}

func newTxFixture() *txFixture {
	log := &txLog{}
	tx := &fakeTx{log: log}
	conn := &fakeConn{log: log, tx: tx}
	return &txFixture{
		log:      log,
		tx:       tx,
		conn:     conn,
		beginner: &fakeBeginner{log: log, conn: conn},
		flush:    &flushRecorder{},
		logs:     &bytes.Buffer{},
		buffer:   infra.BufferingEventDispatcher{},
	}
}

func (f *txFixture) bus(inner messaging.CommandBus) infra.TransactionalCommandBus {
	return infra.TransactionalCommandBus{
		Inner:        inner,
		Transactions: f.beginner,
		Flush:        f.flush,
		Logger:       slog.New(slog.NewJSONHandler(f.logs, nil)),
	}
}

func sampleEvent() domain.Event {
	return domain.EntryJoined{WaitlistID: ulid.Make(), EntryID: ulid.Make(), Email: "a@example.com"}
}

func TestTransactionalCommandBus(t *testing.T) {
	t.Run("commits and delivers the buffered events after a handler that succeeds", func(t *testing.T) {
		f := newTxFixture()
		event := sampleEvent()
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			return f.buffer.Dispatch(ctx, event)
		}))

		err := bus.Dispatch(context.Background(), "command")

		require.NoError(t, err)
		assert.True(t, f.tx.committed)
		assert.Equal(t, []domain.Event{event}, f.flush.events)
		assert.Equal(t, []string{"begin", "commit", "rollback", "close"}, f.log.all())
	})

	t.Run("hands the handler a context that carries the transaction", func(t *testing.T) {
		f := newTxFixture()
		var found bool
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			executor, ok := database.ExecutorFromContext(ctx)
			found = ok && executor == database.Executor(f.tx)
			return nil
		}))

		require.NoError(t, bus.Dispatch(context.Background(), "command"))

		assert.True(t, found)
	})

	t.Run("answers a failed commit as a commit failure with no event delivered and nothing saved", func(t *testing.T) {
		f := newTxFixture()
		f.tx.commitErr = errors.New("connection reset by peer")
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			return f.buffer.Dispatch(ctx, sampleEvent())
		}))

		err := bus.Dispatch(context.Background(), "command")

		var failure infra.CommitFailure
		require.ErrorAs(t, err, &failure)
		assert.False(t, f.tx.committed)
		assert.Empty(t, f.flush.events)
	})

	t.Run("wraps every kind of commit error whatever the driver reported", func(t *testing.T) {
		for _, driverErr := range []error{&pq.Error{Code: "08006"}, context.DeadlineExceeded, sql.ErrConnDone} {
			f := newTxFixture()
			f.tx.commitErr = driverErr
			bus := f.bus(handlerFunc(func(context.Context, any) error { return nil }))

			err := bus.Dispatch(context.Background(), "command")

			var failure infra.CommitFailure
			assert.ErrorAs(t, err, &failure, driverErr.Error())
		}
	})

	t.Run("completes the commit when the request context is cancelled just before it", func(t *testing.T) {
		f := newTxFixture()
		requestCtx, cancel := context.WithCancel(context.Background())
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			if err := f.buffer.Dispatch(ctx, sampleEvent()); err != nil {
				return err
			}
			cancel()
			return nil
		}))

		err := bus.Dispatch(requestCtx, "command")

		require.NoError(t, err)
		assert.True(t, f.tx.committed)
		require.Len(t, f.flush.events, 1)
	})

	t.Run("begins the transaction on a context the request cannot cancel", func(t *testing.T) {
		f := newTxFixture()
		requestCtx, cancel := context.WithCancel(context.Background())
		bus := f.bus(handlerFunc(func(context.Context, any) error { return nil }))

		require.NoError(t, bus.Dispatch(requestCtx, "command"))
		cancel()

		assert.NoError(t, f.tx.beginCtx.Err())
	})

	t.Run("takes the connection with the request context so the wait stays inside the deadline", func(t *testing.T) {
		f := newTxFixture()
		requestCtx, cancel := context.WithTimeout(context.Background(), time.Hour)
		defer cancel()
		bus := f.bus(handlerFunc(func(context.Context, any) error { return nil }))

		require.NoError(t, bus.Dispatch(requestCtx, "command"))

		deadline, ok := f.beginner.connCtx.Deadline()
		assert.True(t, ok)
		assert.False(t, deadline.IsZero())
	})

	t.Run("delivers the events on a context detached from the request", func(t *testing.T) {
		f := newTxFixture()
		requestCtx, cancel := context.WithCancel(context.Background())
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			if err := f.buffer.Dispatch(ctx, sampleEvent()); err != nil {
				return err
			}
			cancel()
			return nil
		}))

		require.NoError(t, bus.Dispatch(requestCtx, "command"))

		assert.Equal(t, []error{nil}, f.flush.ctxErrs)
	})

	t.Run("drops the buffered events when the handler fails and rolls back", func(t *testing.T) {
		f := newTxFixture()
		refusal := domain.ErrFullWaitlist
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			_ = f.buffer.Dispatch(ctx, sampleEvent())
			return refusal
		}))

		err := bus.Dispatch(context.Background(), "command")

		assert.ErrorIs(t, err, refusal)
		assert.Empty(t, f.flush.events)
		assert.Equal(t, []string{"begin", "rollback", "close"}, f.log.all())
	})

	t.Run("gives the deadline failure when the deadline passed and the handler returned an error", func(t *testing.T) {
		f := newTxFixture()
		requestCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			<-ctx.Done()
			return domain.ErrFullWaitlist
		}))

		err := bus.Dispatch(requestCtx, "command")

		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.NotErrorIs(t, err, domain.ErrFullWaitlist)
		assert.False(t, f.tx.committed)
		assert.NotContains(t, f.log.all(), "commit")
	})

	t.Run("gives the deadline failure when a lock wait cancelled by the deadline surfaces as query_canceled", func(t *testing.T) {
		f := newTxFixture()
		requestCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			<-ctx.Done()
			return &pq.Error{Code: "57014"}
		}))

		err := bus.Dispatch(requestCtx, "command")

		assert.ErrorIs(t, err, context.DeadlineExceeded)
		var pqErr *pq.Error
		assert.False(t, errors.As(err, &pqErr))
	})

	t.Run("gives the deadline failure and does not commit when the deadline passed before the commit", func(t *testing.T) {
		f := newTxFixture()
		requestCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			<-ctx.Done()
			return nil
		}))

		err := bus.Dispatch(requestCtx, "command")

		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.False(t, f.tx.committed)
		assert.NotContains(t, f.log.all(), "commit")
		assert.Empty(t, f.flush.events)
	})

	t.Run("rolls back and closes the connection after a panic in the handler", func(t *testing.T) {
		f := newTxFixture()
		bus := f.bus(handlerFunc(func(context.Context, any) error { panic("boom") }))

		assert.Panics(t, func() { _ = bus.Dispatch(context.Background(), "command") })

		assert.Equal(t, []string{"begin", "rollback", "close"}, f.log.all())
	})

	t.Run("returns the connection failure without beginning a transaction", func(t *testing.T) {
		f := newTxFixture()
		f.beginner.connErr = errors.New("dial tcp: connection refused")
		bus := f.bus(handlerFunc(func(context.Context, any) error { return nil }))

		err := bus.Dispatch(context.Background(), "command")

		assert.ErrorIs(t, err, f.beginner.connErr)
		assert.Empty(t, f.log.all())
	})

	t.Run("closes the connection when beginning the transaction fails", func(t *testing.T) {
		f := newTxFixture()
		f.conn.beginErr = errors.New("begin failed")
		bus := f.bus(handlerFunc(func(context.Context, any) error { return nil }))

		err := bus.Dispatch(context.Background(), "command")

		assert.ErrorIs(t, err, f.conn.beginErr)
		assert.Equal(t, []string{"begin", "close"}, f.log.all())
	})

	t.Run("never changes the reply when a listener fails and logs the failure once without request data", func(t *testing.T) {
		f := newTxFixture()
		f.flush.failWith = errors.New("listener exploded")
		bus := f.bus(handlerFunc(func(ctx context.Context, _ any) error {
			return f.buffer.Dispatch(ctx, sampleEvent())
		}))

		err := bus.Dispatch(context.Background(), "command")

		require.NoError(t, err)
		assert.True(t, f.tx.committed)
		assert.Equal(t, 1, bytes.Count(f.logs.Bytes(), []byte("\n")))
		assert.NotContains(t, f.logs.String(), "a@example.com")
	})
}

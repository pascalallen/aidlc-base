# Reliability Design: u1-waitlist-service

Inputs: the `nfr-requirements` of this Unit (`reliability-requirements.md`), the `rules` (BR5.6 to BR5.8, BR6.1) and the `functional-spec`. No pattern here reaches the domain or the handlers' business logic.

## Patterns

| Pattern | Where it sits | Requirement |
|---|---|---|
| Transaction decorator | `TransactionalCommandBus` in infrastructure wraps the application's `CommandBus` port. For each command it takes a connection with the request context (`db.Conn(ctx)`, so the wait is inside the deadline), begins the transaction on `context.WithoutCancel(ctx)`, stores the transaction in the context under an infrastructure-private key, runs the inner bus, and then decides. Statements inside the handler use the request context, so the deadline and a caller's disconnect abort a statement and roll the transaction back. | NFR3.1 |
| Deferred rollback | Because the transaction is begun on a context nothing cancels, `database/sql` never rolls it back by itself. The decorator therefore defers, on every path including a panic in a handler, a `Rollback()` (a no-op after a commit) followed by `Close()` of the `*sql.Conn` taken with `db.Conn(ctx)`; a `*sql.Conn` returns to the pool only when it is closed, so without the `Close()` each command would keep one of the 20 connections. The `TxBeginner` double of the row below exposes the close, and a unit test finds it called after a commit, a rollback and a panic. | NFR3.1, BR5.7 |
| Deadline check after the handler | When the handler returns an error, or just before the commit, the decorator tests `errors.Is(ctx.Err(), context.DeadlineExceeded)` on the request context. When it is true the transaction is rolled back and the failure is the deadline failure (503, nothing changed), whatever the handler's own error was: this covers a lock wait cancelled by the deadline, which lib/pq reports as the server's `query_canceled` (57014) and not as a context error. A caller's disconnect (`context.Canceled`) is not checked before the commit: the commit completes and the change is saved. | NFR3.1, BR5.6 |
| Commit on a context nothing cancels | Otherwise the decorator calls `Commit()` on the transaction begun on the detached context, which the deadline and a disconnect can no longer cancel; the success reply follows the commit. | NFR3.1 |
| Failed commit changes nothing | Every error returned by `Commit()` is wrapped in the decorator's own `CommitFailure` type, whatever the driver reported. `ErrorClassifier` tests for `CommitFailure` before any other rule and answers 500 (BR5.8): the outcome of a commit whose connection dropped is unknown, so it must never be answered 503, which tells a caller that nothing changed. The buffered events are dropped. | NFR3.2, NFR4.3 |
| Events after commit only | `BufferingEventDispatcher` implements the application's `EventDispatcher` port; handlers call it after persisting, and it appends to a buffer held in the context. After a successful commit the decorator delivers the buffer through the synchronous dispatcher on a context detached from the request. A listener's failure is logged once without request data and never changes the reply: the change is saved and is answered with its success reply. The buffer is discarded on rollback or failure. | NFR3.2 |
| Transaction seam for tests | The decorator depends on a small infrastructure interface, `TxBeginner` (`Conn(ctx)` then `BeginTx(ctx)`, `Commit()`, `Rollback()`), which `*sql.DB` adapts. Unit tests use a test double of it: a commit that errors, a commit that fails when its begin context was cancelled, and a begin that records the context it received. | NFR3.1, NFR3.2 |
| Error classifier | `ErrorClassifier` in infrastructure maps, after the `CommitFailure` rule, a storage error to 503 when it is a connection refused, a broken or closed pooled connection (`driver.ErrBadConn`, `io.EOF`, `net.Error`), a DNS failure, a connection timeout, or a `*pq.Error` of class 08 or code 57P01, 57P02 or 57P03, raised before the commit was issued. One further rule, applied after the `CommitFailure` rule and for commands and queries alike: when the request context's error is `context.DeadlineExceeded`, the failure is 503, whatever the underlying error was (a pool wait that expired, a lock wait cancelled as 57014, or a read cancelled at 5 seconds). The decorator's deadline check on a command is the same rule applied before the commit. Anything else is 500. | NFR4.3, BR5.6, BR5.7 |
| Startup sequence | `main` runs: load config, connect with retry, migrate once, build the container, listen. The retry pings every second for 30 seconds and exits non-zero with an error message when none succeeds. | NFR4.2, NFR4.4 |
| Migration at startup | `golang-migrate` runs from the embedded `migrations/` directory (`//go:embed`) over the connected database. `migrate.ErrNoChange` is success; any other error, including a dirty schema, exits non-zero naming the migration before the listener opens. The tool's own advisory lock serialises two instances. | NFR4.1, NFR4.4 |
| Graceful shutdown | `signal.NotifyContext` for SIGTERM and SIGINT; `http.Server.Shutdown` with a 10 second context; the process then exits 0. Compose sets `stop_grace_period: 15s`. | NFR4.5 |
| Recovery without a process restart | The pool opens new connections when the database returns; no state in the service has to be rebuilt, so the next request after the database is back succeeds. | NFR4.3 |

## ADRs

### ADR-011 Transaction decorator on the command bus

- **Context.** A command's change, its lock and its events must commit or roll back together, and the commit must not be cancelled by the request deadline (Decided rule of Domain Design). Handlers must not hold infrastructure.
- **Decision.** Wrap the `CommandBus` port in an infrastructure decorator that owns begin, commit, rollback and the event flush, with the transaction travelling in the context.
- **Consequences.** Handlers stay free of transaction code and remain testable on in-memory adapters; the repository adapter takes the transaction from the context and fails loudly when none is present; one transaction per command is a rule of the bus, not of each handler.
- **Alternatives Rejected.** A `UnitOfWork` port called from each handler (every handler repeats begin and commit, and the detached-context rule would be copied into each); a Gin middleware opening the transaction (it would cover queries and couple the transaction to HTTP).

### ADR-012 Buffer events and deliver after commit

- **Context.** The application rules dispatch events only after the change is persisted, and BR6.1 says a failed commit delivers none.
- **Decision.** Handlers dispatch through a buffering adapter of the `EventDispatcher` port; the decorator flushes after the commit.
- **Consequences.** A listener never sees an event for a change that rolled back; an event raised in a handler is delivered only when the decorator is on the path, so the in-memory test bus used by application tests must flush explicitly.
- **Alternatives Rejected.** Dispatching immediately and compensating on rollback (a listener cannot undo what it did); an outbox table (a durable queue is out of scope for one instance and no listener has side effects beyond the process).

### ADR-013 Fail fast at startup, serve 503 afterwards

- **Context.** The person chose best-effort availability with no health endpoint (Q2 A): retry the database for 30 seconds at startup, then exit; a request that cannot reach it is 503.
- **Decision.** Startup connect with a bounded retry and exit on failure; while running, classify a connectivity failure as 503 and let the pool recover.
- **Consequences.** An orchestrator that restarts failed containers makes the retry loop cheap; no readiness signal exists, so a caller sees 503 rather than a not-ready status.
- **Alternatives Rejected.** Serving while disconnected (breaks NFR4.2); retrying forever (hides a bad `DATABASE_URL`); a health endpoint (the person declined it).

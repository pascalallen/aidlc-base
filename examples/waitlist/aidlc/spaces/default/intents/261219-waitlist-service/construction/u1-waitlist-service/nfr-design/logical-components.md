# Logical Components: u1-waitlist-service

Inputs: the `nfr-requirements` and the `ddd-hex-domain-model` of this Unit. Each component below exists only to meet an NFR; the layer is its directory under `internal/waitlist/`.

| Component | Layer | Role | Requirement |
|---|---|---|---|
| `TransactionalCommandBus` | infrastructure/messaging | Decorates the `CommandBus` port: connection, begin, commit or rollback, event flush | NFR3.1, NFR3.2 |
| `BufferingEventDispatcher` | infrastructure/messaging | `EventDispatcher` adapter that buffers per transaction | NFR3.2 |
| `SynchronousEventDispatcher` | infrastructure/messaging | Delivers the flushed events in process | NFR3.2 |
| `ErrorClassifier` | infrastructure/http | Maps a failure to 422, 404, 409, 503 or 500 | NFR4.3, NFR5.4 |
| `Deadline` | infrastructure/http | Middleware that sets a 5 second deadline on the request context, outermost after `RequestLog`, so the lock wait, the pool wait and every read are bounded | NFR3.1, NFR4.3 |
| `TxBeginner` | infrastructure/persistence | Seam over `*sql.DB` (`Conn`, `BeginTx`, `Commit`, `Rollback`, `Close`) with a test double | NFR3.1, NFR3.2 |
| `RequestLog` | infrastructure/http | One JSON line per request | NFR5.7 |
| `Recover` | infrastructure/http | Panic to a JSend 500 with no request data | NFR5.6 |
| `BodyLimit` | infrastructure/http | 1 MiB body cap | NFR5.9 |
| `PostgresWaitlistRepository` | infrastructure/persistence | Row lock then Entry read; save; unique-violation mapping | NFR1.1 to NFR1.3, NFR2.1, NFR5.3 |
| `PostgresWaitlistReader` | infrastructure/persistence | Position and summary reads | NFR1.3 |
| `SystemClock` | infrastructure/clock | The `Clock` adapter | NFR2.2 |
| `Database` | infrastructure/database | Pool of 20, connect with 30 second retry, embedded migrations | NFR4.1, NFR4.2, NFR4.4 |
| `Config` | infrastructure/config | Reads `DATABASE_URL`, `LISTEN_ADDR` | NFR5.5 |
| `Server` | infrastructure/http | Gin engine, routes, graceful shutdown | NFR4.5, NFR5.1 |

```mermaid
flowchart LR
  Client --> Server --> BodyLimit --> RequestLog --> Recover --> Action
  Action --> TransactionalCommandBus --> Handler --> PostgresWaitlistRepository
  Handler --> BufferingEventDispatcher
  Action --> QueryBus --> QueryHandler --> PostgresWaitlistReader
  PostgresWaitlistRepository --> PostgreSQL
  PostgresWaitlistReader --> PostgreSQL
```

Text fallback: a request passes the body limit, the request log and the recovery middleware to a closure action; a command goes through the transaction decorator to its handler and the repository; a query goes through the query bus to the reader; both reach PostgreSQL.

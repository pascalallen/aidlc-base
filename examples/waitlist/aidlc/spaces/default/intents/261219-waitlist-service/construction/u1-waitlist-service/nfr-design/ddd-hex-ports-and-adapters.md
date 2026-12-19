# Ports and Adapters

Inputs: the `nfr-requirements`, the `ddd-hex-domain-model` and the `logical-components` of this Unit.

## Ports

| Port | Direction | Declared in | Operations |
|---|---|---|---|
| `CreateWaitlist`, `JoinWaitlist`, `PromoteNextEntry` | driving | application | one command each, one handler each |
| `ReadPosition`, `ReadWaitlistSummary` | driving | application | one query each, one handler each |
| `CommandBus`, `QueryBus` | driving | application/messaging | dispatch a command or a query with a context |
| `EventDispatcher` | driven | application/messaging | dispatch an event with a context |
| `WaitlistRepository` | driven | domain | find with lock then Entries; save |
| `WaitlistReader` | driven | application | read a Position; read a summary |
| `Clock` | driven | application | now |

## Adapters

| Adapter | Port | Wraps | Translation |
|---|---|---|---|
| Gin closure actions | the five driving ports | HTTP and JSON | decode, build one command or query, dispatch, map the result to a JSend envelope |
| `TransactionalCommandBus` | `CommandBus` | `database/sql` transaction | begins, commits, rolls back, flushes events |
| `BufferingEventDispatcher` | `EventDispatcher` | a per-transaction buffer | holds events until commit |
| `PostgresWaitlistRepository` | `WaitlistRepository` | PostgreSQL through `lib/pq` | rows to aggregate and back; unique violation to the repeated-email failure |
| `PostgresWaitlistReader` | `WaitlistReader` | PostgreSQL | counts the waiting Entries into a Position or a summary |
| `SystemClock` | `Clock` | the process clock | current time |

## Command and Query Sides

Commands go through `TransactionalCommandBus`, whose handlers use `WaitlistRepository` in the transaction the bus began. Queries go through the `QueryBus` to handlers that use `WaitlistReader` with no transaction and no lock. Both sides share one PostgreSQL store (CQRS without event sourcing). Events are buffered by `BufferingEventDispatcher` and delivered by the synchronous dispatcher after the commit.

## Non-Functional Requirements

| ID | Met by |
|---|---|
| NFR1.1 | `PostgresWaitlistRepository` row lock; pool of 20 in `Database` |
| NFR1.2 | unique index and violation mapping in `PostgresWaitlistRepository` |
| NFR1.3 | lock-then-read inside one repository method |
| NFR2.1 | the same row lock around `PromoteNextEntry` |
| NFR2.2 | `Clock` read after the lock; INV7 in the Waitlist aggregate |
| NFR3.1 | `TransactionalCommandBus` detached commit context |
| NFR3.2 | `TransactionalCommandBus` and `BufferingEventDispatcher` |
| NFR4.1, NFR4.4 | `Database` embedded migrations, run before the listener |
| NFR4.2 | `Database` connect retry |
| NFR4.3 | `ErrorClassifier` |
| NFR4.5 | `Server` graceful shutdown and the Compose stop grace period |
| NFR5.1 | `Server` with no authentication middleware |
| NFR5.2, NFR5.9 | value objects and `BodyLimit` |
| NFR5.3 | parameterised SQL in the persistence adapters |
| NFR5.4 | `ErrorClassifier` fixed 500 message |
| NFR5.5 | `Config` |
| NFR5.6 | `RequestLog`, `Recover` and the violation logging |
| NFR5.7, NFR5.8 | `RequestLog` and the error mapper |
| NFR6.1 to NFR6.10 | the stack of `tech-stack-decisions`, unchanged by this design |

No pattern is placed in the domain layer or in a handler's business logic.

## Decisions

ADR-008 to ADR-014 are in `security-design.md`, `scalability-design.md`, `reliability-design.md` and `observability-design.md`; each carries Context, Decision, Consequences and Alternatives Rejected.

- ADR-008 validate in value objects; ADR-009 own request log and recovery.
- ADR-010 row lock on the Waitlist.
- ADR-011 transaction decorator on the command bus; ADR-012 buffer events and deliver after commit; ADR-013 fail fast at startup and serve 503 afterwards.
- ADR-014 one structured logger on standard output.

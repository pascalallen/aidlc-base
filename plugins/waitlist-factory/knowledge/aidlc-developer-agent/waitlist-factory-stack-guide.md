# Waitlist stack guide (waitlist-factory)

File layout and signatures for one command end to end, `JoinWaitlist`. Other commands and queries follow the same path.

## Files

| Step | File |
|---|---|
| Action | `internal/waitlist/infrastructure/http/join_waitlist_action.go` |
| Command and handler | `internal/waitlist/application/command/join_waitlist.go` |
| Aggregate | `internal/waitlist/domain/waitlist.go` |
| Repository interface | `internal/waitlist/domain/waitlist_repository.go` |
| SQL repository | `internal/waitlist/infrastructure/database/postgres_waitlist_repository.go` |
| Event | `internal/waitlist/domain/entry_joined.go` |
| Migration | `internal/waitlist/infrastructure/database/migrations/NNNNNN_<name>.up.sql` and `.down.sql` |
| Bus and dispatcher ports | `internal/waitlist/application/messaging/` (`CommandBus`, `QueryBus`, `EventDispatcher` interfaces) |
| Bus and dispatcher adapters | `internal/waitlist/infrastructure/messaging/` (synchronous in-process implementations) |
| Wiring | `internal/waitlist/infrastructure/container/wire.go` (hand-written) and `wire_gen.go` (generated) |

## Signatures

- Action: `func JoinWaitlist(bus messaging.CommandBus) gin.HandlerFunc` (the infrastructure action imports the application `messaging` package), which binds the request, builds `command.JoinWaitlist{ID, WaitlistID, Email}` and responds through the JSend responder.
- Command: `type JoinWaitlist struct { ID string; WaitlistID string; Email string }`.
- Handler: `func (h JoinWaitlistHandler) Handle(ctx context.Context, cmd JoinWaitlist) error`, with exported dependency fields `Waitlists domain.WaitlistRepository` and `Events messaging.EventDispatcher`, registered by struct literal when wiring; `messaging` is the application-layer package `internal/waitlist/application/messaging`.
- Aggregate: `func (w *Waitlist) Join(entryID ulid.ULID, email string, now time.Time) (EntryJoined, error)`, refusing a full Waitlist and a repeated email with typed errors declared in the domain.
- Repository: `GetByID(ctx context.Context, id ulid.ULID) (*Waitlist, error)` returning `nil, nil` when absent, and `Save(ctx context.Context, w *Waitlist) error`.
- Event: `type EntryJoined struct { WaitlistID, EntryID ulid.ULID; Email string; OccurredAt time.Time }`.

## Flow

The action dispatches the command on the command bus; the handler loads the Waitlist, calls `Join`, saves it and dispatches the returned event after the save; the action maps a typed domain error to a JSend `fail` response and any other error to `error`.

A query such as an Entry's Position reads through a query port in the application layer and computes the Position from the waiting Entries on each call.

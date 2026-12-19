# Scalability Design: u1-waitlist-service

Inputs: the `nfr-requirements` of this Unit (`scalability-requirements.md`), the `entities` and the `functional-spec`. The service is one instance with no load target (Q1 C), so this design is about concurrency correctness on one Waitlist, not growth.

## Patterns

| Pattern | Where it sits | Requirement |
|---|---|---|
| Pessimistic row lock per Waitlist | The `WaitlistRepository` adapter's `LoadForUpdate(ctx, id)` runs `SELECT ... FROM waitlists WHERE id = $1 FOR UPDATE` as the first statement of every command that changes a Waitlist (join, promote). Commands on different Waitlists do not contend. | NFR1.1, NFR2.1 |
| Lock then read | After the lock is held, the same adapter method reads the Entries in a second statement in the same transaction. Under PostgreSQL's default READ COMMITTED each statement takes a fresh snapshot, so the second read sees every Entry an earlier command committed before it released the lock. The two statements are one method so a caller cannot swap their order. | NFR1.3 |
| Unique-index backstop | The unique index on (waitlist_id, normalised email) refuses a repeated email even if the lock were bypassed. The adapter maps its violation to the typed repeated-email failure, so a race never surfaces as 500. | NFR1.2 |
| Strictly increasing join time | The `Clock` driven port is read by the handler after the lock is held and passed into the aggregate, which applies INV7: the join time is the clock value, or the latest existing join time plus 1 µs when the clock value is not later. Because the lock serialises joins, the latest join time read is final. | NFR2.2 |
| Bounded pool | `SetMaxOpenConns(20)` and the request deadline of BR5.6 bound waiting: a request that gets no connection within its deadline is answered 503. | NFR1.1 |
| Single instance | The in-process buses and the event dispatcher deliver events inside the instance after commit; no distributed lock, queue or leader election exists. | NFR1.1 |

## ADRs

### ADR-010 Lock the Waitlist row, not serialise in the application

- **Context.** Every command on a Waitlist must see the effect of earlier commands on it (capacity, repeated email, head of the queue), and the project's Decided rule fixes one aggregate per Waitlist.
- **Decision.** `SELECT ... FOR UPDATE` on the Waitlist row inside the command's transaction, with the Entries read after it, backed by the unique index.
- **Consequences.** Correctness holds with any number of instances at the storage level even though only one is supported; waiting costs a pool connection (R-15, accepted); the lock is held to commit, so a slow handler delays the next command on that Waitlist.
- **Alternatives Rejected.** An in-process mutex per Waitlist (correct only for one instance and invisible to the database tests); optimistic versioning with retry (needs a retry loop and a version column, and a burst of joins would mostly fail); SERIALIZABLE isolation (serialisation failures need retries and still need the unique index).

# Units of Work: Waitlist Service

## Decomposition

The design has one bounded context (`waitlist`), one component (`WaitlistManagement`) and one aggregate (the Waitlist, holding its Entries). Every requirement FR1 to FR7 changes or reads that aggregate, and a second Unit on it would break the rule that an aggregate has one owning Unit. The person chose one service Unit with the packaging inside it (Q1 A, Q2 A). [Q1] [Q2]

Inputs: the `components` catalogue (`components.md`, one component), the `requirements` (`requirements.md`, FR1 to FR7 and NFR1 to NFR6) and the `decisions` (`decisions.md`, ADR-001 to ADR-007).

## Units

| Unit ID | Directory | Kind | Complexity |
|---|---|---|---|
| U1 | u1-waitlist-service | service | L |

## U1. u1-waitlist-service

- **Description:** The whole Waitlist service: a deployable Go program that creates Waitlists, takes joins, answers Position and summary reads and promotes the head Entry, on PostgreSQL.
- **Bounded context:** `waitlist`, the whole of it.
- **Component:** `WaitlistManagement`.
- **Aggregates owned:** `Waitlist` (root, holding its `Entry` entities) with invariants INV1 to INV7 from the context map. It is the only Unit, so it is the only owner.
- **Deployment model:** standalone: one process, one PostgreSQL database, run under Docker Compose; one instance only.

### Responsibilities

- Domain layer: the `Waitlist` aggregate with `Create`, `Join` and `PromoteNext`, the `Entry` entity, value objects for the normalised email, name and capacity, the domain events `WaitlistCreated`, `EntryJoined` and `EntryPromoted`, and the `WaitlistRepository` port.
- Application layer: the commands create a Waitlist, join a Waitlist and promote the next Entry, with one handler each; the queries read a Position and read a Waitlist summary, with one handler each, through the `WaitlistReader` port; the `Clock` port; the command bus, query bus and event dispatcher ports.
- Infrastructure layer: PostgreSQL adapters for both ports with hand-written SQL, the per-command transaction decorator and the row lock on the Waitlist, the unique index on Waitlist and normalised email, golang-migrate migrations applied at startup, the synchronous in-process buses and dispatcher, the Gin actions and JSend responses, the 5 second request deadline and the 503 reply, Google Wire wiring, and `cmd/waitlist`.
- Packaging inside the Unit: the Dockerfile, the Docker Compose file, `bin/up`, `bin/down`, `bin/exec`, and the done-gate steps of NFR6.
- Tests, written first: domain and application tests on in-memory adapters, integration tests on PostgreSQL with one database per test, and the concurrency tests of NFR1 and NFR2.

### Implementation notes and constraints

- Go, Gin with JSend, `database/sql` with `lib/pq`, golang-migrate, Google Wire; the layout of the project rules: `cmd/waitlist/` and `internal/waitlist/{domain,application,infrastructure}/`.
- The commit of each command runs on a context without the request deadline, so a saved change is never answered as 503. [Decided]
- The summary reply carries the Waitlist's identity, name, capacity and waiting count. [Decided]
- No authentication, no comments in code, no Makefile.
- Open risks the person accepted: R-03 (the load cost of every Entry ever joined) and R-15 (connection pool exhaustion under a lock burst).

### Likely repos

This work records no repos. The Unit changes the one `waitlist` module in this project.

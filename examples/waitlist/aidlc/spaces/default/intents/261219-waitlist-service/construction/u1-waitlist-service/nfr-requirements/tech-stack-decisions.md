# Tech Stack Decisions: u1-waitlist-service

The stack is fixed by the project rules of the waitlist-factory plugin and the ddd-hex rules, so each row records the choice and the reason, not an open decision. Inputs: the `functional-spec` and `rules` of this Unit and the `requirements` NFR3, NFR4 and NFR6.

| ID | Choice | Rationale |
|---|---|---|
| NFR6.1 | Go, at the version in the service's `go.mod` | project rule; the Gate of NFR6 runs against it |
| NFR6.2 | Gin for HTTP with JSend envelopes, one closure per action | project rule; each action builds one command or query |
| NFR6.3 | PostgreSQL through `database/sql` and `lib/pq` with hand-written SQL and no ORM | project rule; the row lock and the unique index of NFR1 need exact SQL |
| NFR6.4 | golang-migrate `.up.sql` and `.down.sql` pairs applied at startup | project rule; NFR4.1 needs an empty database to start |
| NFR6.5 | Google Wire for dependency injection, `wire_gen.go` generated and never edited | project rule; the Gate checks `wire diff` exits 0 |
| NFR6.6 | A synchronous in-process command bus, query bus and event dispatcher, with `context.Context` in every handler | project rule; one instance, so no durable queue |
| NFR6.7 | `github.com/oklog/ulid/v2` for identities, stored as `CHAR(26)`, the only domain library | project rule; ADR-001 |
| NFR6.8 | testify for tests; PostgreSQL tests behind the `integration` build tag, each with its own database | project rule and the Decided rule of Units Generation; `go test ./...` passes without a database |
| NFR6.9 | Docker Compose publishing the service on host port 18080 and PostgreSQL on host port 15432, with `bin/up`, `bin/down` and `bin/exec` and no Makefile | project rule and the Decided rule of Units Generation |
| NFR6.10 | The Gate: `gofmt -l .` prints nothing, `go vet ./...`, `go build ./...`, `go test -race -cover ./...`, govulncheck and `go run -mod=mod github.com/google/wire/cmd/wire diff ./...` exiting 0, plus the tagged tests of the approved verification command | NFR6 and the approved verification command |

## Alternatives not taken

An ORM, a durable job queue, a second service and an authentication library were not taken: the project rules exclude an ORM, the service has one instance, and NFR5 names no authentication.

## Stack

- Write the service in Go, at the version in the service's `go.mod`.
- Lay the module out as `cmd/waitlist/` for the entry point and `internal/waitlist/{domain,application,infrastructure}/` for the one bounded context.
- Serve HTTP with Gin and answer with JSend envelopes.
- Write each HTTP action as a closure that builds one command or query and maps its result to a JSend response.
- Store data in PostgreSQL through `database/sql` and `lib/pq` with hand-written SQL, and use no ORM.
- Write migrations as golang-migrate `.up.sql` and `.down.sql` pairs under `internal/waitlist/infrastructure/database/migrations/`, and run them at startup.
- Wire dependencies with Google Wire: write `wire.go` by hand, generate `wire_gen.go`, and never edit `wire_gen.go`.
- Run commands, queries and events in process through a command bus, a query bus and an event dispatcher, and pass `context.Context` to every handler.
- Declare the command bus, query bus and event dispatcher interfaces as application-layer ports in `internal/waitlist/application/messaging/`, and implement them as synchronous in-process adapters in `internal/waitlist/infrastructure/messaging/`.
- Give each handler exported dependency fields for its ports and register handlers by struct literal when wiring.
- Add no authentication, authorisation or user accounts; this product has none.

## Domain libraries

- The domain libraries of this project are `github.com/oklog/ulid/v2`; name no other library as one without an ADR.

## Conventions

- Identify every entity with a ULID stored as `CHAR(26)`.
- Give every entity a factory constructor, a `CreatedAt` and a nullable `ModifiedAt`.
- Return `nil, nil` from a repository read that finds nothing, and let the handler decide what that means.
- Compute a position from the waiting Entries on every read and never store it.
- Run the service under Docker Compose with `bin/up`, `bin/down` and `bin/exec`, and add no Makefile.
- Write no explanatory comments; put rationale in the pull request or an ADR.
- Keep the compiler and tool directives the toolchain needs, `//go:build wireinject`, `//go:generate` and `//go:embed`; they are not comments for the rule above.

## Tests

- Use testify, and name each `t.Run` case as a sentence that states the behaviour.
- Give each integration test its own database and have it remove the rows it created.

## Gate

- The service is done only when `gofmt -l .` prints nothing, `go vet ./...`, `go build ./...`, `go test -race -cover ./...` and govulncheck pass, and `go run -mod=mod github.com/google/wire/cmd/wire diff ./...` exits 0.

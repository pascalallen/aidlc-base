# Project-Level Rules

> Project-specific specialisation and corrections. Loaded after `org.md` and
> `team.md` as strict-additive guidance.
> Populated by practices-discovery and the self-learning loop.
>
> Use sparingly: most teams don't need a project layer. Reach for it
> only when this specific project needs stable, durable guidance beyond the
> team practice (for example, package-specific release checks or an additional
> regression suite for a legacy component).

## Way of Working

<!-- Project-specific specialisation. Example: -->
<!-- This monorepo requires package-scoped branch names and a package owner -->
<!-- review in addition to the team's normal merge policy. -->
<!-- A project that merges into another branch than team.md names says so on its own line, read before team.md's: -->
<!-- - **Integration branch**: develop -->

## Walking Skeleton

<!-- Project-specific specialisation. Example: -->
<!-- The walking skeleton must exercise the legacy service adapter as well -->
<!-- as the new service boundary. -->

## Testing Posture

<!-- Project-specific specialisation. -->
Methodology: tdd

## Guard Policy

<!-- Project-specific. Mode: strict, relaxed, or off. Strict here holds for every intent, whatever one person asks in chat; relaxed or off here applies to every intent whose policy came from its scope, unless the person sets another; changing this line changes it. A section under the retired Change Control heading, written by an earlier release, is still read. -->

## Deployment

<!-- Project-specific specialisation. -->

## Code Style

<!-- Project-specific specialisation. -->

## Tech Stack

<!-- Technology choices locked for this project. -->

## Decided

<!-- Decisions made in earlier stages that should not be re-asked. -->
<!-- Format: DECIDED: [decision] (Stage [slug], [date]) -->

## Scope Overrides

<!-- Custom scope rules for this project. -->

## Forbidden

<!-- Populated by practices-discovery affirmation gate. -->
<!-- Format: - NEVER [behavior] (affirmed [date]) -->
<!-- Example: - NEVER throw exceptions across service layer boundaries (affirmed 2026-05-17) -->

## Mandated

<!-- Populated by practices-discovery affirmation gate. -->
<!-- Format: - ALWAYS [behavior] (affirmed [date]) -->
<!-- Example: - ALWAYS use Result<T,E> for fallible operations in service layer (affirmed 2026-05-17) -->

## Corrections

<!-- Project-specific corrections from human feedback. -->
<!-- Format: NEVER/ALWAYS [behavior] (learned [date]) -->

## Rules from the waitlist-factory plugin
<!-- plugin:waitlist-factory:rules:0:a6634016 -->
<!-- The waitlist-factory plugin owns this section and plugin sync rewrites it; put the team's own rules in team.md, outside this section. -->
### Stack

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

### Domain libraries

- The domain libraries of this project are `github.com/oklog/ulid/v2`; name no other library as one without an ADR.

### Conventions

- Identify every entity with a ULID stored as `CHAR(26)`.
- Give every entity a factory constructor, a `CreatedAt` and a nullable `ModifiedAt`.
- Return `nil, nil` from a repository read that finds nothing, and let the handler decide what that means.
- Compute a position from the waiting Entries on every read and never store it.
- Run the service under Docker Compose with `bin/up`, `bin/down` and `bin/exec`, and add no Makefile.
- Write no explanatory comments; put rationale in the pull request or an ADR.
- Keep the compiler and tool directives the toolchain needs, `//go:build wireinject`, `//go:generate` and `//go:embed`; they are not comments for the rule above.

### Tests

- Use testify, and name each `t.Run` case as a sentence that states the behaviour.
- Give each integration test its own database and have it remove the rows it created.

### Gate

- The service is done only when `gofmt -l .` prints nothing, `go vet ./...`, `go build ./...`, `go test -race -cover ./...` and govulncheck pass, and `go run -mod=mod github.com/google/wire/cmd/wire diff ./...` exits 0.
<!-- /plugin:waitlist-factory:rules:0:a6634016 -->

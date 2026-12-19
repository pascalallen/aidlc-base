---
target: code-generation
plugin: waitlist-factory
adds:
  scopes:
    - waitlist-factory-service
fragments:
  - anchor: before-step:3
    order: 200
---

## fragment: before-step:3

### Step 2c (waitlist-factory): Lay the plan out for the waitlist service

- Place every file under `cmd/waitlist/` or `internal/waitlist/{domain,application,infrastructure}/`, and put the SQL migrations as `.up.sql` and `.down.sql` pairs under `internal/waitlist/infrastructure/database/migrations/`.
- Plan `wire.go` as a file to write and `wire_gen.go` as a file to generate with `go generate`; never plan an edit to `wire_gen.go`.
- Plan each command and query along the path in `waitlist-factory-stack-guide.md`: action, command or query, handler, aggregate, repository interface, SQL repository, event.
- Plan no authentication and no explanatory comments; keep the directives `//go:build wireinject`, `//go:generate` and `//go:embed` where the toolchain needs them.

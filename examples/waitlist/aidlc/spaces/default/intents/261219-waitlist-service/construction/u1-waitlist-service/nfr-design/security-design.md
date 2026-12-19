# Security Design: u1-waitlist-service

Inputs: the `nfr-requirements` of this Unit (`security-requirements.md`) and the `rules` of the Functional Design. Every pattern sits in infrastructure or in a domain value object; none sits in a handler's business logic.

## Patterns

| Pattern | Where it sits | Requirement |
|---|---|---|
| No authentication | The Gin router is built with the recovery, request-log and body-limit middleware only. No auth middleware, no user type, no token or credential column exists. | NFR5.1 |
| Boundary validation, two steps | Step one, in the driving adapter: the action reads the body through a size-limited reader and decodes it; an unreadable body is invalid input (422) before any command is built. The Waitlist identity and the `email` query parameter reach the action as raw text. Step two, in the domain: `Email`, `WaitlistName` and `Capacity` value objects refuse an invalid value when created, and the action maps that refusal to 422 in the order of `rules.md` (invalid input first, then an unknown Waitlist). A Waitlist identity that is not a valid ULID is not invalid input: the handler reports it as an unknown Waitlist and the action answers 404 (BR5.5, ADR-004), after the Email has been judged. The rules live once, in the value objects; the adapter holds no copy. | NFR5.2 |
| Body limit | A middleware wraps `Request.Body` with `http.MaxBytesReader` at 1 MiB; the body-too-large error is mapped to 422. Name and email lengths are counted with `utf8.RuneCountInString`; capacity is parsed as a 64-bit integer and refused above 2147483647 so the 4-byte column never overflows. | NFR5.9 |
| Parameterised SQL | Every repository and query-port statement uses `$n` placeholders through `QueryContext`, `ExecContext` or `QueryRowContext`. No `fmt.Sprintf` builds SQL. The lock statement and the insert statement are string constants. | NFR5.3 |
| Error translation boundary | One infrastructure error mapper turns a domain refusal into its status and a typed infrastructure failure into 503 or 500. The 500 body is the fixed message `internal error` in a JSend error envelope; the driver error goes to the log only. | NFR5.4 |
| Configuration from the environment | `config.Load()` reads `DATABASE_URL` and `LISTEN_ADDR` (default `:8080`) and returns a named error when `DATABASE_URL` is unset; `main` exits non-zero on it. The Compose file is the only tracked file with a password, a local-development value. | NFR5.5 |
| Own logger and recovery | The router uses `gin.New()`, not `gin.Default()`. A `RequestLog` middleware writes the one line of NFR5.7; a `Recover` middleware catches a panic, logs the panic value's type and the route template without request data, and answers 500 in a JSend error envelope. | NFR5.6 |
| Violation logged by class | When an insert fails on the unique index, the adapter inspects `*pq.Error`, logs only its `Code` and `Constraint`, and drops `Message` and `Detail`, which carry the email. The adapter turns the violation into the typed failure the handler maps to a repeated-email refusal. | NFR5.6 |

## ADRs

### ADR-008 Validate in value objects, not in the adapter

- **Context.** NFR5.2 needs every input judged before logic runs, and the project rules keep business rules out of adapters.
- **Decision.** The domain value objects own every format and length rule; the driving adapter only decodes and maps a refusal to its status.
- **Consequences.** One place changes when a rule changes; the adapter test checks mapping, the domain test checks the rule. The adapter must pass raw text so that the order of `rules.md` holds.
- **Alternatives Rejected.** Validation tags on request structs (a second copy of the rules, and a framework import that the domain cannot share); validation in the handler (mixes the rule with orchestration).

### ADR-009 Own request log and recovery in place of Gin's defaults

- **Context.** Gin's default logger records the full request URI including the query string, which holds the email on a Position read; its default recovery writes the request dump.
- **Decision.** Build the engine with `gin.New()` and the two own middlewares of the table above.
- **Consequences.** The email never reaches a log through the framework; the service owns the log format. Two small middlewares are code to maintain and test.
- **Alternatives Rejected.** `gin.Default()` with a custom `LogFormatter` (the recovery still dumps requests); a reverse proxy that strips the query (outside this service, A2).

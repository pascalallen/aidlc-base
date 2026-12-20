# Observability Design: u1-waitlist-service

Inputs: the `nfr-requirements` of this Unit (`observability-requirements.md`). The person asked for one log line per request and nothing else (Q2 A).

## Patterns

| Pattern | Where it sits | Requirement |
|---|---|---|
| Request log line | `RequestLog` Gin middleware in infrastructure. After the handler returns it writes one JSON object through a `log/slog` `JSONHandler` on standard output with the fields `method`, `route` (Gin's `FullPath()` template such as `/waitlists/:id/entries`, never the raw path), `status` and `duration_ms`. It reads no query string, header or body. | NFR5.7 |
| Unnamed failure log | The error mapper, when it answers 500, logs once at error level with the failure's type and message through the same logger, with no request data; the reply carries only the fixed message. The `*pq.Error` case logs `Code` and `Constraint` only. | NFR5.8, NFR5.6 |
| Startup and fatal messages | `main` writes the startup retry, the migration failure and the listen address through the same logger; they are the only other output. | NFR4.2 |

## Not designed

No metrics, tracing, dashboards, alerts or health endpoint.

## ADR-014 One structured logger on standard output

- **Context.** One log line per request and no other signal is required; the project runs under Compose, which collects standard output.
- **Decision.** Use the standard library `log/slog` with a JSON handler, created in `main` and passed to the middleware and error mapper, with no logging framework.
- **Consequences.** No dependency is added; the log format is the standard library's; a field is added in one place.
- **Alternatives Rejected.** A third-party logging library (a dependency for one line per request); Gin's default logger (writes the query string, see ADR-009).

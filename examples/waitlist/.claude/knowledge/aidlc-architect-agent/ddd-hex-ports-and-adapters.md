# Ports and Adapters in Logical Design (ddd-hex)

Adds a procedure to the hexagonal section of `architecture-patterns.md`. Use it in NFR Design, where the method's Logical Design happens. Where the CQRS section there calls for separate read stores fed by events, this plugin's rules take precedence: one store, separate command and query handlers, unless an ADR says otherwise.

## Ports

- A driving port is a use case the outside world calls: one command or one query, served by its handler.
- A driven port is a dependency the core calls: a repository, a query reader, a clock, an identity generator, a message publisher, a client for another context.
- Repository interfaces are declared in the domain layer. Every other driven port is declared in the application layer, in the terms of the use case that needs it.
- A port's operations use domain types and plain values. No transport, storage or vendor type appears in them.

## Adapters

- One adapter per port per technology. A test adapter in memory exists for every driven port.
- A driving adapter (an endpoint, a consumer, a scheduled job, a command-line entry) parses input, builds one command or query, dispatches it and maps the result or the typed failure to its own format.
- A driven adapter translates between the domain and the dependency. An anti-corruption layer is a driven adapter.
- Wiring that chooses which adapter implements which port lives in infrastructure.

## Placing non-functional requirements

Put each pattern where it can be tested and swapped without touching the domain:

| Requirement kind | Usual place |
|---|---|
| Retry, timeout, circuit breaker | The driven adapter for that dependency |
| Caching | A decorator adapter around a query port |
| Authentication | The driving adapter |
| Authorisation | The command or query handler, using a domain decision where the rule is a business rule |
| Idempotency | The command handler, keyed by an identity supplied in the command |
| Rate limits, request size | The driving adapter |
| Audit, metrics, tracing | A decorator around handlers or adapters |
| Data integrity rules | The aggregate's invariants |

Every pattern chosen gets an ADR, and the ports-and-adapters record names the `NFRx.y` it meets.

## Checks

- Every external dependency of the Unit has a driven port and an adapter.
- Every entry into the Unit has a driving adapter that dispatches exactly one command or query.
- No pattern from the table sits in the domain layer, except integrity rules as invariants.

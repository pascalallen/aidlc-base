# CQRS without Event Sourcing (ddd-hex)

This plugin's CQRS is a split of use cases, not of stores. It takes precedence over the CQRS section of the architect's `architecture-patterns.md`, which describes separate read stores fed by events: that is a larger choice a project makes only through an ADR.

## The split

- A command names an intent in the imperative (`LendCopy`). Its handler loads one aggregate through its repository, calls one method on the root, saves the aggregate and dispatches the events it raised. It returns success or a typed failure and no domain data.
- A query names the data it returns (`LoansOfMember`). Its handler reads through a query port and returns plain data shaped for the caller. It never loads an aggregate to change it and never writes.
- Both sides use the same store by default. The query port may read the tables the command side writes, with whatever query suits the screen.

## Handlers

- One handler per command or query, with no business rule in it: load, call the domain, persist, dispatch.
- A handler that needs a new identity takes it from the command; the caller generated it. A caller that needs data after a command runs a query.
- A handler dispatches domain events only after the save succeeds, so no reaction sees a change that was rolled back.
- A dispatcher or bus between the driving adapter and the handler is optional. Use one when there are several handlers to route to or cross-cutting decorators to apply; otherwise inject the handler directly and record that choice as an ADR.

## Reactions to events

- A reaction is a handler for a domain event. It runs a command against another aggregate, or calls a driven port.
- A reaction that must survive a crash goes through a durable queue adapter; record the choice and its delivery guarantee as an ADR.

## Tests

- Command handler: in-memory repository and event recorder; assert the saved state, the events and the typed failures.
- Query handler: an in-memory query port or the real store in an integration test; assert the returned shape.
- No test of a command asserts on a returned domain object, because there is none.

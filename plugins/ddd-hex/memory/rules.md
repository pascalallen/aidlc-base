## Layers

- Apply these layer rules to new Units and to code already laid out in these layers. In existing code organised another way, change it in place, follow its structure, and record the gap as a finding instead of restructuring it, unless the Intent asks for the restructuring.
- Split every Unit that holds business logic into three layers: domain, application and infrastructure. A Unit with no business logic has no domain layer and says so.
- Put each source file in exactly one layer, and make the layer visible in its path through a `domain`, `application` or `infrastructure` directory.
- Let infrastructure import application and domain, and let application import domain.
- Let domain import only itself, the language's standard library, and the domain libraries the project's own rules name.
- Name a library as a domain library only when it is small, pure and does no I/O, such as one for identifiers or decimals; never name a framework or anything that reaches a network, disk, clock or process.
- Never import a framework, driver, transport, persistence or messaging library in the domain or application layer.
- In code already laid out in these layers, accept an import against the direction only when `ddd-hex-layering-allow.json` lists it with an ADR that records the trade-off; add a new deviation with its ADR in the same change, and never widen an entry to make new code pass.
- Keep an in-memory fake for a port in the test files beside the test that uses it; share one across packages from a test-support package inside the layer that declares the port (application for application ports, domain for repository interfaces), imported only by test files; never put a fake in infrastructure or import it from non-test code.
- Judge a test file by the layer of its directory like any other file; an application test that needs a real adapter is an integration test, so place it under infrastructure or cover it with a deviation and its ADR.

## Domain

- Give every entity an identity that never changes and a factory constructor that refuses an invalid state.
- Make every value object immutable, validate it when it is created, and compare it by value.
- Treat each aggregate as the only transaction boundary: one command changes one aggregate, and other aggregates are referenced by identity.
- Change an aggregate only through its root, and keep each of its invariants true after every change.
- Declare one repository interface per aggregate root, in the domain layer, and implement it in infrastructure.
- Name every domain event in the past tense after the fact it records.
- Pass the current time into domain code as an argument; never read a clock in the domain layer.

## Application

- Model every use case as either a command or a query, each with exactly one handler.
- Let a command change state and return only success or a typed failure; a caller that needs a new identity supplies it in the command.
- Let a query read and return data, and change nothing.
- Keep business rules out of handlers: a handler loads, calls the domain, persists and dispatches.
- Dispatch domain events only after the change that raised them is persisted.
- Read for queries through a query port, not through an aggregate repository.
- Use CQRS without event sourcing: command and query handlers share one store unless an ADR records a different choice.

## Infrastructure

- Implement every port with an adapter in infrastructure, and keep transport, persistence, messaging and dependency wiring only there.
- Let a driving adapter translate its input into one command or query, dispatch it and map the result to its own format, nothing more.
- Never let an adapter type appear in a domain or application signature.

## Ubiquitous language

- Take every name in the model, the code and the artifacts from the project's glossary or the context map's ubiquitous language.
- Add a new term to the glossary in the same change that introduces it, with the terms it replaces.
- Give each bounded context its own meaning for a shared word, and never let one context use another context's model.

## Decisions

- Record a choice as an ADR when it is hard to reverse, would surprise a newcomer, and came from a real trade-off.
- Write each ADR with Context, Decision, Consequences and Alternatives Rejected.

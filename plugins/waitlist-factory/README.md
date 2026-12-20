# waitlist-factory

A Factory for the AI-DLC engine: it carries one product's stack, vocabulary and default Scope, and builds on the `ddd-hex` Base. The product is a small waitlist service in Go: people join a named Waitlist and get a Position, and an operator promotes the Entry at the head.

## What it adds

- `memory/rules.md`, project-level rules: the Go, Gin, JSend, PostgreSQL, golang-migrate, Wire and synchronous-messaging stack, identifiers, tests and the service's gate. It names the one domain library the Base allows (`github.com/oklog/ulid/v2`) and states that the product has no authentication.
- `knowledge/aidlc-shared/`: the waitlist vocabulary and rules, loaded by every agent, so requirements, design and code use the same terms.
- `knowledge/aidlc-developer-agent/`: the file layout and signatures of one command end to end.
- `scopes/waitlist-factory-service.md`: the default Scope, covering requirements, the design stages the Base contributes to, code generation, and build and test.
- Contributions to `code-generation` (layout and the generated-file rule) and `build-and-test` (the gate commands); the other contributions only add the Scope to a stage (initialization, requirements, domain design, units, delivery planning, functional design, NFR requirements and design).

It restates nothing the Base says about layers, aggregates or CQRS.

## Depends on the Base

```json
"dependencies": ["core@>=2.12.0 <3.0.0", "ddd-hex@^0.1.0"]
```

The Factory's fragments use a higher `order` than the Base's, so on `code-generation` and `build-and-test` the Base's text comes first and the Factory's follows.

## Compose both

```bash
aidlc plugin validate plugins/waitlist-factory --with plugins/ddd-hex
aidlc plugin test plugins/waitlist-factory --install <project> --harness claude --with plugins/ddd-hex
```

Install the Base first, then this plugin, through the harness's plugin store. Run the Scope with `--scope waitlist-factory-service`.

## Test methodology

The Scope cannot carry a methodology: `testStrategy` sets test volume only, and the engine refuses a `Methodology:` line in plugin memory. A project resolves its Testing Contract from the `## Testing Posture` section of its own `team.md` or `project.md`. To build test-first, the product team records `Methodology: tdd` in either file, by hand under `## Testing Posture` in the project's `project.md` (the Scope skips practices discovery), and checks the result with `aidlc engine testing-posture`. Checked against engine 2.12.0.

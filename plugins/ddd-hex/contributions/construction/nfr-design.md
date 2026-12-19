---
target: nfr-design
plugin: ddd-hex
adds:
  produces:
    - ddd-hex-ports-and-adapters
  consumes:
    - artifact: ddd-hex-domain-model
      required: false
fragments:
  - anchor: after-step:5
    order: 100
---

## fragment: after-step:5

### Step 5b (ddd-hex): Logical design as ports and adapters

This is the method's Logical Design: extend the Unit's domain model with the patterns that meet its non-functional requirements. Read `<record>/construction/{unit-name}/functional-design/ddd-hex-domain-model.md` when it exists. Write `ddd-hex-ports-and-adapters.md` to this stage's per-unit record dir and fill every section of its template.

- Give every external dependency of the Unit a driven port declared in the domain or application layer, and one adapter in infrastructure that implements it.
- Give every way into the Unit a driving adapter that translates its input into one command or query.
- Describe the command side and the query side: which handler serves each, which store each reads or writes, and when domain events are dispatched.
- Place each pattern chosen in Step 4 (retry, circuit breaker, cache, rate limit and the like) in an adapter or around a handler, never in the domain layer, and name the `NFRx.y` it meets.
- Record one ADR per pattern chosen, with Context, Decision, Consequences and Alternatives Rejected.

A Unit with no business logic, such as a `spec` or `packaging` Unit, writes each section as `None` with the reason.

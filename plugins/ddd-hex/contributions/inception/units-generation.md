---
target: units-generation
plugin: ddd-hex
adds:
  consumes:
    - artifact: ddd-hex-context-map
      required: false
fragments:
  - anchor: after-step:2
    order: 100
  - anchor: after-step:5
    order: 100
---

## fragment: after-step:2

### Step 2b (ddd-hex): Plan Units along bounded contexts

Read `<record>/inception/domain-design/ddd-hex-context-map.md` when it exists. Propose a decomposition in which each Unit maps to one bounded context, or to a named part of one, and say which in the plan. When the work seems to need a Unit across two contexts, split it along the context boundary; ask the person only to choose between candidate splits, never whether to allow the span.

## fragment: after-step:5

### Step 5b (ddd-hex): Check Unit and aggregate ownership

In `unit-of-work.md`, give every Unit that holds business logic its bounded context and the aggregates it owns. Each aggregate has exactly one owning Unit: when two Units would change the same aggregate, merge the Units or split the aggregate, and record the choice as an ADR. A Unit that owns no aggregate says so and names the Unit that owns the logic it serves.

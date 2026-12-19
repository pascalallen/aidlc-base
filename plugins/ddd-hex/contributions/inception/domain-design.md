---
target: domain-design
plugin: ddd-hex
adds:
  produces:
    - ddd-hex-context-map
fragments:
  - anchor: after-step:3
    order: 100
---

## fragment: after-step:3

### Step 3b (ddd-hex): Strategic design before the component catalogue

Before you write `components.md`, find the bounded contexts and write `ddd-hex-context-map.md` to this stage's record dir, beside `components.md`. Fill every section of its template.

- Draw a context boundary wherever a word changes meaning, a rule changes owner, or a part of the business changes at a different rate.
- List each context's ubiquitous language: the terms its people use and what each means there.
- Name the aggregates each context owns, with the root entity and the invariants it protects.
- Classify each pair of contexts that talk with one relationship pattern and say what crosses the boundary.

Then build the component catalogue inside those contexts: every component belongs to exactly one bounded context, and every entity a component owns sits in an aggregate of that context. Record each context boundary that had a viable alternative as an ADR in `decisions.md` in Step 5.

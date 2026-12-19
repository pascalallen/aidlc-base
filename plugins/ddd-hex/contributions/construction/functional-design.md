---
target: functional-design
plugin: ddd-hex
adds:
  produces:
    - ddd-hex-domain-model
  consumes:
    - artifact: ddd-hex-context-map
      required: false
fragments:
  - anchor: after-step:4
    order: 100
---

## fragment: after-step:4

### Step 4b (ddd-hex): Tactical design of the Unit

This is the method's Domain Design: model the Unit's business logic independent of any infrastructure. Write `ddd-hex-domain-model.md` to this stage's per-unit record dir, beside `entities.md` and `rules.md`, and fill every section of its template.

- Group the entities of `entities.md` into aggregates with one root each; reference other aggregates by identity only.
- State each invariant as a sentence a test can check and tie it to the business rule (`BRx.y`) in `rules.md` that it enforces.
- Mark which attributes are value objects: immutable, validated on creation, compared by value.
- Derive the Unit's commands and queries from its workflows in `functional-spec.md`: a command changes one aggregate and returns only success or a typed failure; a query changes nothing.
- Name each domain event in the past tense and give it the aggregate that raises it.
- Declare one repository interface per aggregate root, in domain terms, with no storage detail.

Take every name from the context map's ubiquitous language for this Unit's bounded context. A Unit that owns no aggregate writes each section as `None` and names the Unit that owns the logic.

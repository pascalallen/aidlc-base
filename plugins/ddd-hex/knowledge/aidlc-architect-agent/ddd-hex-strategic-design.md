# Strategic Design (ddd-hex)

Adds a procedure to `ddd-patterns.md`, which defines bounded contexts and the context-mapping patterns. Read that file for the definitions; this one says how to find contexts and turn them into Units.

## Finding bounded contexts

Work from the requirements and stories, not from the data model.

1. List the nouns and verbs the stories use. Mark each noun whose meaning or rules differ between two groups of stories: that difference is a candidate boundary.
2. Group the stories by who owns the decision they describe. A rule with two owners is two contexts or one unclear requirement; ask.
3. Group the remaining stories by how often they change and why. Parts that change for different reasons belong in different contexts.
4. Name each context after the part of the business it serves, in the business's words.
5. Check: every story belongs to one context; a story that needs two contexts names the relationship it crosses.

Prefer fewer, larger contexts at first. Split when a word starts meaning two things, not before.

## Writing the context map

For each pair of contexts that exchange anything, record one relationship and what crosses it: a command, a query, or a published domain event. Choose the pattern from `ddd-patterns.md`. Defaults:

- Two contexts the same team builds: customer-supplier, with the upstream context publishing events or offering queries.
- An external system or a legacy model: anti-corruption layer in the downstream context, as a driven adapter.
- Avoid a shared kernel unless the shared model is small, stable and owned by one team; record it as an ADR.

## From contexts to Units

- A Unit is a bounded context or a named part of one. A Unit never spans two contexts, because its domain layer would then hold two models. When the work seems to need one, split it along the context boundary and ask the person only to choose between candidate splits.
- Every aggregate has exactly one owning Unit. Two Units that must change one aggregate in one transaction are one Unit.
- Integration between Units follows the context map: the relationship pattern becomes the contract in `contract-design`.

## Checks before the gate

- Each component in `components.md` belongs to one context.
- Each context lists its terms, and no term is used in a context that does not list it.
- Each aggregate has a root, an owning context and at least one invariant.
- Each boundary with a viable alternative has an ADR.

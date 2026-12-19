# Context Map

## Bounded Contexts

One row per bounded context: its name, its purpose in one sentence, and the components of `components.md` it contains. Every component appears in exactly one context.

## Context Relationships

One row per pair of contexts that talk: upstream, downstream, the relationship pattern (customer-supplier, conformist, anti-corruption layer, open host service, published language, shared kernel or separate ways) and what crosses the boundary.

## Ubiquitous Language

Per context, each term with its meaning in that context. A word that means different things in two contexts is listed under both.

## Aggregates

Per context, each aggregate with its root entity and the invariants it protects, one sentence each.

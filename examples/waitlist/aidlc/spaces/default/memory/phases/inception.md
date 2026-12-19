# Inception Phase Guardrails

These rules apply to every stage whose `phase: inception` declaration
imports them as the matching phase rule.

## Requirements Quality

- Requirements must be testable and verifiable — each requirement must have a clear pass/fail criterion
- Avoid ambiguous language ("fast", "easy", "user-friendly") unless paired with a measurable threshold
- Never carry forward unresolved contradictions between requirements; surface and resolve them explicitly

## Architecture Standards

- Architecture decisions require trade-off analysis — document at least two alternatives considered
- All ADRs must include: Context, Decision, Consequences, and Alternatives Rejected
- Security and compliance implications must be addressed for every major architectural decision

## User Stories

- User stories follow Given/When/Then (BDD) format for acceptance criteria
- Each story must identify the actor, the action, and the business value
- Stories must be independently testable — avoid stories that only make sense in sequence

## Traceability

- Do not introduce new requirements in inception without documenting their origin

## Corrections

## Rules from the ddd-hex plugin
<!-- plugin:ddd-hex:rules:0:d3f0111e -->
<!-- The ddd-hex plugin owns this section and plugin sync rewrites it; put the team's own rules in team.md, outside this section. -->
- Find the bounded contexts before the components, and place every component inside exactly one bounded context.
- Map each Unit to one bounded context, or to a named part of one. When the work seems to need a Unit across two contexts, split it along the context boundary; ask the person only to choose between candidate splits.
- Name every aggregate with its root, its owning bounded context and the invariants it protects.
- State each invariant as a sentence a test can check.
<!-- /plugin:ddd-hex:rules:0:d3f0111e -->

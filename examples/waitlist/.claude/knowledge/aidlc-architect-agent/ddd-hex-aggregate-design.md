# Aggregate Design (ddd-hex)

Adds a design procedure to the tactical patterns in `ddd-patterns.md`. Read that file for what entities, value objects, aggregates, domain events and repositories are.

## Design from invariants

An aggregate exists to keep a set of invariants true in one transaction. Design it in this order:

1. Write each invariant as a sentence a test can check: "A member holds at most five active loans", not "loans are limited".
2. For each invariant, list the data that must be consistent at the moment it is checked.
3. The smallest cluster of entities that holds that data is the aggregate. Its root is the entity the invariant is about.
4. Any rule that can tolerate a delay is not an invariant of this aggregate: enforce it through a domain event and a reaction, across aggregates.

When two candidate aggregates keep needing the same transaction, the boundary is wrong: merge them or move the invariant.

## Shape rules

- External code holds the root's identity, never a reference to an inner entity.
- Every change is a method on the root named after the business action (`lend`, `return`), not a setter.
- A method checks every invariant it can break and returns a typed failure instead of reaching an invalid state.
- A method that records a fact raises a past-tense domain event; the application layer dispatches it after persistence.
- The current time is an argument of every method that needs it.
- Identities are generated outside the aggregate and passed in.

## Value objects

Promote an attribute to a value object when it has its own validity rules, units, or operations (an amount with a currency, a date range, an address). A value object validates in its factory, has no setters, and two with equal attributes are equal.

## Repository per aggregate root

The repository interface speaks the domain language: load by identity, save the whole aggregate, and the few lookups a command needs to find its aggregate. Reporting and list screens are queries; they read through a query port, not this repository.

## Checks

- Every aggregate has at least one invariant, and every invariant traces to a business rule (`BRx.y`).
- No command changes two aggregates.
- No entity is reachable from outside except through its root.

# Layering (ddd-hex)

How the three layers look in code, in any language. This plugin's rules take precedence over the general advice in `code-generation-patterns.md` to organise by feature rather than by layer: organise by bounded context first, then by layer inside each context, so a feature stays together and its layers stay separate.

## What goes where

| Layer | Holds | Imports |
|---|---|---|
| domain | entities, value objects, aggregates, domain events, repository interfaces, domain errors | itself and the standard library only |
| application | commands, queries, their handlers, driven ports other than repositories, application errors | domain |
| infrastructure | adapters for every port, driving adapters, configuration, dependency wiring, entry points | application and domain |

The layer of a file is visible in its path through a `domain`, `application` or `infrastructure` directory, so a script can check the import direction from paths alone.

## Signatures

- Domain and application signatures use domain types, plain values and the language's standard types. A request object, a row, a client or a framework context never appears in them.
- A handler receives its ports through its constructor and its command or query as its argument.
- The current time and new identities reach the domain as arguments, supplied by a clock port and an identity port in the application layer.
- Failures are typed values or error types declared in the domain or application layer, and an adapter maps them to its own format.

## Order of work

1. Domain: write the invariant tests, then the aggregate and value objects that pass them.
2. Application: write each handler's tests against in-memory adapters, then the handler.
3. Infrastructure: write each adapter with its integration test, then the driving adapters and the wiring.

## Checking the direction

Add a check to the build that fails on a wrong import: an import linter rule, an architecture test, or a short script that maps each file to its layer from its path and each import to the layer of its target. It fails when:

- a file under `domain` imports anything outside `domain` and the standard library;
- a file under `application` imports anything under `infrastructure`.

# Layering (ddd-hex)

How the three layers look in code, in any language. This plugin's rules take precedence over the general advice in `code-generation-patterns.md` to organise by feature rather than by layer: organise by bounded context first, then by layer inside each context, so a feature stays together and its layers stay separate.

This applies to new Units and to code already laid out in these layers. In existing code organised another way, change it in place, follow its structure, and record the gap as a finding instead of restructuring it, unless the Intent asks for the restructuring.

## What goes where

| Layer | Holds | Imports |
|---|---|---|
| domain | entities, value objects, aggregates, domain events, repository interfaces, domain errors | itself, the standard library, and the domain libraries the project's rules name (small, pure, no I/O: identifiers, decimals) |
| application | commands, queries, their handlers, driven ports other than repositories, application errors | domain |
| infrastructure | adapters for every port, driving adapters, configuration, dependency wiring, entry points | application and domain |

The layer of a file is visible in its path through a `domain`, `application` or `infrastructure` directory, so a script can check the import direction from paths alone.

## Recorded deviations

Code already laid out in these layers may import against the direction on purpose. Accept such an import only when `ddd-hex-layering-allow.json`, in the project directory, lists it:

```json
{ "deviations": [ { "from": "internal/app/application/**", "import": "example.com/m/internal/app/infrastructure/messaging", "adr": "docs/adr/0002-buses.md", "reason": "handlers dispatch through the in-process bus" } ] }
```

- `from` is a path glob over the importing file, `import` an import prefix that matches on a path-segment boundary, `adr` a file that exists, `reason` non-empty text.
- A new deviation needs its ADR in the same change. Never widen an entry to make new code pass.
- The layering check reports allowed imports apart from findings, and fails on an entry that matched nothing in a scan of the tree, so delete an entry when its imports are gone.

## Test-only adapters

- Keep an in-memory fake for a port in the test files beside the test that uses it.
- Share a fake across packages from a test-support package inside the layer that declares the port (application for application ports, domain for repository interfaces). Only test files import it; never put a fake in infrastructure or import it from non-test code.
- A test file is judged by the layer of its directory like any other file. An application test that needs a real adapter is an integration test: place it under infrastructure, or cover it with a deviation and its ADR.

## Signatures

- Domain and application signatures use domain types, plain values and the language's standard types. A request object, a row, a client or a framework context never appears in them.
- A handler receives its ports when it is built, by constructor or by wiring, never by looking them up, and its command or query as its argument.
- The current time and new identities reach the domain as arguments, supplied by a clock port and an identity port in the application layer.
- Failures are typed values or error types declared in the domain or application layer, and an adapter maps them to its own format.

## Order of work

The project's Testing Contract decides when tests are written relative to the code. Inside that contract, build in this order:

1. Domain: the aggregates and value objects, with tests of their invariants.
2. Application: each handler, with tests against in-memory adapters.
3. Infrastructure: each adapter with its integration test, then the driving adapters and the wiring.

## Checking the direction

Add a check to the build that fails on a wrong import: an import linter rule, an architecture test, or a short script that maps each file to its layer from its path and each import to the layer of its target. It fails when:

- a file under `domain` imports anything other than `domain`, the standard library and the named domain libraries;
- a file under `application` imports anything under `infrastructure`.

When no file sits under a `domain`, `application` or `infrastructure` directory, the check reports that it found no layers. It never reports that as a pass.

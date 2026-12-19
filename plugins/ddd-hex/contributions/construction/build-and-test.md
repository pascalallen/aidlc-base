---
target: build-and-test
plugin: ddd-hex
fragments:
  - anchor: after-step:2
    order: 100
---

## fragment: after-step:2

### Step 2b (ddd-hex): Check the dependency direction

Add a layer check to `build-instructions.md` as a build verification step, with the exact command that runs it. The check fails when a domain file imports anything other than the domain layer, the standard library and the domain libraries the project's rules name, or when an application file imports infrastructure. Use the language's own tooling (an import linter, an architecture test, or a script over the import graph), run it with the build, and report its result with the build results.

When the code has no `domain`, `application` or `infrastructure` directories, report that the layer check found no layers to check. Never report it as passed.

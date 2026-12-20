---
target: build-and-test
plugin: ddd-hex
adds:
  sensors:
    - layering
fragments:
  - anchor: after-step:2
    order: 100
---

## fragment: after-step:2

### Step 2b (ddd-hex): Check the dependency direction

Add a layer check to `build-instructions.md` as a build verification step, with the exact command that runs it. The check fails when a domain file imports anything other than the domain layer, the standard library and the domain libraries the project's rules name, or when an application file imports infrastructure. Run the plugin's layering check over the source root, `bun {{HARNESS_DIR}}/tools/aidlc-sensor-layering.ts --root <source root>`; it reads Go and TypeScript/JavaScript, prints one JSON line with `layered_files` and exits 1 on any finding and when it finds no layer directories. For another language, or for a rule it cannot see, use the language's own tooling (an import linter, an architecture test, or a script over the import graph) beside it. The check reads `ddd-hex-layering-allow.json` from the directory it runs in, so run it from the project directory. It moves each import the file lists, with its ADR, to `allowed`, and fails on a malformed file, on an entry whose ADR is missing and on an entry that matched nothing. Report `allowed_count` and the `unused` entries with the build results, beside the findings.

Run the check with the build and report its result with the build results.

When the code has no `domain`, `application` or `infrastructure` directories, the check reports `layered_files: 0` with a reason and exits 1: report that the layer check found no layers to check. Never report it as passed.

# Build log

## Epic #1: a base and a factory that prove the chain

- #8 base: the `ddd-hex` Base with organisation rules, phase rules, six contributions and architect and developer knowledge; anchors checked against engine 2.12.0, zero drops. Review found four defects (a test-order rule against the engine's Testing Contract, a contradictory Unit rule, no limit for existing code, no domain-library extension point), fixed in a second commit.
- #9 verify-drop-report: `bin/verify` prints the compose report before it fails.
- #12 verify-dependency-ranges: `bin/verify` fails when the engine or a base is outside a plugin's declared range; the engine's compose test does not check it. Found by a hand mutant in the factory work.
- #10 docs: README and `docs/method-map.md`; quick start commands run in a scratch project. Review corrected the traceability claim, a reversed dependency arrow and the second diagram's edges.
- #11 factory: the `waitlist-factory` Factory on `ddd-hex@^0.1.0` with project rules, shared vocabulary, a stack guide and a default Scope of 12 stages. Review moved the vocabulary to shared knowledge, put the bus ports in the application layer, exempted Go directives from the no-comments rule, replaced a git-dependent Wire check with `wire diff` and added delivery planning to the Scope.
- #13 sensor: the `layering` Sensor and its tool (Go and TypeScript/JavaScript, `--root` mode), 45 tests, ADR 0003. Review found sibling imports misjudged under layer-named parent directories, an unlayered tree reported as a pass, two untested guards and a line-count error; a second pass replaced prefix trimming with the nearest-layer rule for import targets.
- #15 renovate-zizmor: Renovate config (engine pin with the README badge, Bun, GitHub Actions by digest, Go modules, the zizmor release) and a zizmor workflow audit that fails on findings; actions pinned to commit SHAs. Validated with Renovate's validator and a local dry run; zizmor exits 14 on a planted unsafe workflow. Review moved the audit from code scanning upload to a failing check.
- #16 demo: `examples/waitlist`, the Go service engine 2.12.0 built through the Base and the Factory in 28 headless turns, with its run record. An AI agent replied for the owner; three Gate changes requested; no human-presence waiver. Review ran the HTTP flow and concurrency checks against PostgreSQL and found no wrong behaviour; ports bound to localhost after review; the engine's harness files left out of git; adapter placement filed as #17. CI sets up Go from the demo's `go.mod`.

## Epic #19: a second factory in its own repository

- #21 deviations: `ddd-hex-layering-allow.json` lets an existing layered codebase record imports against the direction, each tied to an ADR that exists; the layering Sensor reads it in both modes, fails on a malformed file, a missing ADR or (in `--root` mode) an entry that matched nothing inside the scanned root. The Base now says where test-only fakes live (#17). ADR 0004; `ddd-hex` and `waitlist-factory` 0.2.0. Review found the first fake rule contradicting the tool, unused entries failing a scan of another root, and six untested guards; two fix passes, 19/19 guards proven.

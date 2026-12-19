# aidlc-base

Plugins for the official AI-DLC engine (`awslabs/aidlc-workflows`): a base that carries DDD, hexagonal and CQRS standards, an example product factory built on it, and the demo product that factory produced.

## Commands

```bash
bin/install-engine   # install the engine release pinned in .engine-version
bin/verify           # everything CI runs: validate, compose, plugin tests, demo Go checks
aidlc plugin validate plugins/<name> [--with plugins/<base>]
```

`bin/verify` is the only gate. CI runs the same script with the same pinned versions (`.engine-version`, `.bun-version`, the demo's `go.mod`).

## Layout

- `plugins/ddd-hex/` is the Base: rules, contributions to engine stages, knowledge and the layering sensor. It names no product.
- `plugins/waitlist-factory/` is a Factory: one product's stack, vocabulary and default scope. It depends on the Base by version range.
- `examples/waitlist/` is the Demo: the Go service the Factory produced, with the full record of its run under `aidlc/`.
- `docs/method-map.md` maps each concept of the method to the engine stage that realises it and to what this repository adds.

## Domain docs

- `GLOSSARY.md` is the vocabulary; use its terms and not the ones it lists under _Avoid_.
- `docs/adr/` holds the decisions. Read 0001 before proposing a change to how the plugins relate to the engine.
- `docs/agents/` describes the issue tracker, labels and domain docs for agent skills.

## Rules a newcomer breaks

- Never edit engine files or generated output. A plugin changes a stage only through a contribution under `contributions/<phase>/<slug>.md`.
- Take stage slugs, step anchors and agent names from the pinned engine's files, never from memory. A wrong anchor is dropped without an error at compose time; `bin/verify` fails on any drop.
- `aidlc`, `aidlc-*` and `core` are reserved plugin names.
- Artifacts a plugin produces are named `<plugin>-...`.
- Sensors and plugin tests are TypeScript run by Bun. Sensor manifests are named `sensors/aidlc-<id>.md`.
- The Demo under `examples/` follows DDD, hexagonal architecture and CQRS: the domain layer imports nothing outside itself.
- No code comments. Rationale goes in the pull request body or an ADR.

## Done means

- `bin/verify` is green on the exact tree being pushed.
- A new or changed sensor is shown failing on a planted violation.
- A statement about the engine names the version it was checked against.
- The review invariants in `REVIEW.md` hold.

## Workflow

GitHub issue, then a `feature/<issue#>-<slug>` branch, then a pull request with one or two plain commits. Status lives in the epic issue and `docs/build-log.md`, never here.

## Agents

| Agent | Model | Use for |
|---|---|---|
| `plugin-writer` | sonnet | One item from a brief, in its own worktree; opens the pull request, never merges |
| `plugin-reviewer` | opus | Read-only, refute-by-default review of one pull request against `REVIEW.md` |

Run `/verify` before reporting work done.

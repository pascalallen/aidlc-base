# ddd-hex

The Base plugin for the AI-DLC engine. It teaches the engine's agents to design and build every Unit with Domain-Driven Design, hexagonal architecture and CQRS. It names no product, language or stack; a Factory built on it adds those.

The method's Domain Design and Logical Design steps are where this plugin does its work: strategic design in Inception, tactical design in Functional Design, ports and adapters in NFR Design, and a layered plan and a layer check in Code Generation and Build and Test.

## What it adds

| Stage | Anchor | Adds |
|---|---|---|
| `domain-design` | `after-step:3` | Bounded contexts, ubiquitous language, aggregates and context relationships before the component catalogue; writes `ddd-hex-context-map` |
| `units-generation` | `after-step:2`, `after-step:5` | Units planned along bounded contexts; each aggregate owned by exactly one Unit |
| `functional-design` | `after-step:4` | Aggregates, invariants, value objects, commands, queries, events and repositories per Unit; writes `ddd-hex-domain-model` |
| `nfr-design` | `after-step:5` | Ports, adapters, command and query sides, where each NFR is met, an ADR per pattern; writes `ddd-hex-ports-and-adapters` |
| `code-generation` | `before-step:3` | The plan lists files by layer, states the dependency direction and builds the domain first |
| `build-and-test` | `after-step:2` | A build step that runs the layering check over the source root and fails on an import against the dependency direction |
| `code-generation`, `build-and-test` | `adds.sensors` | The advisory `layering` sensor: fired on each source write in a layer directory, it names the file, line, import and rule broken |

It also ships:

- `memory/rules.md`, organisation-level rules for layers, the domain, the application, infrastructure, the ubiquitous language and decisions, and `memory/phases/` rules for Inception and Construction.
- `memory/templates/` for its three artifacts; the engine's `required-sections` sensor checks their `##` sections at the gate (advisory).
- `tools/aidlc-sensor-layering.ts` and `sensors/aidlc-layering.md`: the layering Sensor. It reads Go and TypeScript/JavaScript imports, infers layers from directory names (ADR 0003) and, with `--root <dir>`, scans a tree and exits 1 on any finding or when it finds no layer directories. Its tests run with `bun test plugins`.
- `knowledge/aidlc-architect-agent/` and `knowledge/aidlc-developer-agent/`: strategic design, aggregate design, ports and adapters, CQRS without event sourcing, layering, and a worked example. They add to the engine's own `ddd-patterns.md` and do not restate it.

## Existing code

Code already laid out in `domain`, `application` and `infrastructure` may import against the direction on purpose. Record each such import in `ddd-hex-layering-allow.json` in the project directory, with the ADR that records the trade-off:

```json
{
  "deviations": [
    {
      "from": "internal/app/application/**",
      "import": "example.com/m/internal/app/infrastructure/messaging",
      "adr": "docs/adr/0002-buses.md",
      "reason": "handlers dispatch through the in-process bus"
    }
  ]
}
```

`from` is a path glob over the importing file, `import` an import prefix matched on a path-segment boundary, `adr` a file that must exist and `reason` required text. The sensor and the `--root` check move matching findings to `allowed` and report `allowed_count`. Entries outside the scanned root are not judged unused. Keep an in-memory fake for a port in the test files beside its test, or in a test-support package inside the layer that declares the port, imported only by test files; never in infrastructure. A malformed file, an entry citing a missing ADR, and, in a `--root` scan, an entry that matched nothing all fail the run. Without the file nothing changes. See ADR 0004.

## Compose it

Install it into a project that already runs the engine, then sync:

```bash
aidlc plugin validate plugins/ddd-hex
aidlc plugin test plugins/ddd-hex --install <project> --harness claude
aidlc plugin build claude <out> --plugin-root plugins/ddd-hex
```

Install the built plugin through the harness's plugin store; its session hook composes it into the project.

A Factory depends on it by range and adds only what is specific to its product:

```json
"dependencies": ["core@>=2.12.0 <3.0.0", "ddd-hex@^0.2.0"]
```

## Engine range

`core@>=2.12.0 <3.0.0`. Anchors and stage slugs were checked against engine 2.12.0.

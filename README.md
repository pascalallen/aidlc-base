# aidlc-base

A base plugin and an example product factory for the AI-Driven Development Life Cycle, built on the official AI-DLC engine.

[![CI](https://github.com/pascalallen/aidlc-base/actions/workflows/ci.yml/badge.svg)](https://github.com/pascalallen/aidlc-base/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/pascalallen/aidlc-base?sort=semver)](https://github.com/pascalallen/aidlc-base/releases)
[![Engine 2.12.0](https://img.shields.io/badge/engine-2.12.0-informational.svg)](.engine-version)

![A one-minute explainer: AI plans and people decide; the Base adds architecture rules to the engine, a Factory adds one product's stack, and together they build a product](docs/preview.gif)

Statements about the engine in this document were checked against engine 2.12.0.

## What this is

[AI-DLC](https://aws.amazon.com/blogs/devops/ai-driven-development-life-cycle/) is a method in which AI plans and executes while people clarify, validate and approve at every step. The [official engine](https://github.com/awslabs/aidlc-workflows) runs that method: it routes work through stages, enforces approval gates and keeps the audit record. A Base is a plugin that carries architecture standards shared by every product. A Factory is a plugin built on the Base that carries one product's stack, vocabulary and defaults. This repository adds a Base, `ddd-hex`, that teaches the engine's agents Domain-Driven Design, hexagonal architecture and CQRS, a worked example Factory, and the demo product that Factory produced.

## How it fits together

```mermaid
flowchart LR
    engine["Engine<br/>core stages, gates, sensors"]
    base["Base: ddd-hex<br/>organisation rules"]
    factory["Factory: waitlist-factory<br/>project rules"]
    product["Product<br/>waitlist service"]
    engine -->|"composes"| base
    factory -->|"depends on by range"| base
    factory -->|"guides the build of"| product
    base -.->|"writes organisation rules into"| engine
    factory -.->|"writes project rules into"| engine
```

The engine layers rules from organisation to team to project. The Base writes its rules at the organisation level, so they apply to every product. The Factory writes its own at the project level and repeats nothing the Base says. Both change engine stages only through contributions, never by editing engine files.

## What the Base adds

| Stage | What `ddd-hex` contributes |
|---|---|
| `domain-design` | Bounded contexts, ubiquitous language, aggregates and context relationships before the component catalogue; writes `ddd-hex-context-map` |
| `units-generation` | Units planned along bounded contexts; each aggregate owned by exactly one Unit |
| `functional-design` | Aggregates, invariants, value objects, commands, queries, events and repositories per Unit; writes `ddd-hex-domain-model` |
| `nfr-design` | Ports, adapters, command and query sides, where each requirement is met, an ADR per pattern; writes `ddd-hex-ports-and-adapters` |
| `code-generation` | A plan that lists files by layer, states the dependency direction and builds the domain first |
| `build-and-test` | A build step that fails on an import against the dependency direction |

The Base also ships organisation-level rules, rules for the Inception and Construction phases, templates for its three artifacts, and knowledge for the architect and developer agents. See [`plugins/ddd-hex/README.md`](plugins/ddd-hex/README.md).

## Quick start

You need the pinned engine and a project that uses the Claude Code harness.

1. Install the engine release pinned in `.engine-version`:

   ```bash
   bin/install-engine
   aidlc version
   ```

   The script downloads the release installer for that version. To install without the script, use the installer in the [engine's getting-started guide](https://awslabs.github.io/aidlc-workflows/).

2. Set up your project for the engine:

   ```bash
   cd your-project
   aidlc config --harness claude
   ```

3. Build the Base for the Claude Code harness. This writes a host plugin and a one-plugin marketplace catalogue to the output directory:

   ```bash
   aidlc plugin build claude /tmp/ddd-hex-dist --plugin-root /path/to/aidlc-base/plugins/ddd-hex
   ```

4. Compose it into your project, from the project directory:

   ```bash
   aidlc engine plugin sync --plugin-root /tmp/ddd-hex-dist
   ```

   Sync merges the contributions into the project's stages, writes the Base's rules into the organisation rule file and copies its templates and knowledge. It reports where the rules and templates landed.

   The engine's own route is the host plugin store. In Claude Code run `/plugin marketplace add /tmp/ddd-hex-dist` and then `/plugin install ddd-hex@ddd-hex`; a hook composes the plugin at the next session start.

5. Run the workflow in Claude Code:

   ```text
   /aidlc Build a REST API for inventory management
   ```

   Check the result any time with `aidlc doctor`.

## Build your own Factory

[`plugins/waitlist-factory/`](plugins/waitlist-factory/) is the worked example.

1. Copy the example directory to `plugins/<your-product>-factory/` and rename the plugin to match its directory. Do not start the name with `aidlc`.
2. In `.aidlc-plugin/plugin.json`, depend on the Base by range, for example `ddd-hex@^0.1.0`, never by path.
3. Replace the stack, vocabulary and default scope with your product's. Leave out anything the Base already says.
4. Run `aidlc plugin validate plugins/<your-product>-factory --with plugins/ddd-hex` and fix every finding.
5. Run `bin/verify`, which composes the Base and then the Factory and fails on any dropped contribution.
6. Compose both into a project, Base first. The Factory's sync composes only when its Base is visible as an installed plugin, so point `CLAUDE_PLUGIN_ROOT` at the Base's build directory for that one command:

   ```bash
   aidlc plugin build claude /tmp/factory-dist --plugin-root /path/to/aidlc-base/plugins/<your-product>-factory
   aidlc engine plugin sync --plugin-root /tmp/ddd-hex-dist
   CLAUDE_PLUGIN_ROOT=/tmp/ddd-hex-dist aidlc engine plugin sync --plugin-root /tmp/factory-dist
   ```

   Without it the engine holds the Factory and says its Base is not installed (checked on engine 2.12.0).

## The Demo

[`examples/waitlist/`](examples/waitlist/) is a Go waitlist service the engine built through the Base and the Factory in one real run: 28 turns, nine approved stages, changes requested at three Gates. Its README says plainly who replied at the Gates, what was edited by hand and what review found; the engine's full record of the run is committed beside the code.

An independent review ran it against PostgreSQL, including 60 simultaneous joins on a Waitlist with capacity 5 (5 accepted) and 200 joins with concurrent promotions (positions without gaps), and found no wrong behaviour.

## Repository layout

```text
plugins/
  ddd-hex/             the Base: rules, contributions, knowledge, templates
    sensors/           the layering sensor
  waitlist-factory/    a Factory built on the Base
examples/
  waitlist/            the Demo: the Go service the Factory produced, with its run record
docs/
  method-map.md        each method concept, the engine stage that realises it, what this adds
  adr/                 decisions
bin/
  install-engine       installs the pinned engine
  verify               the one gate
```

## Development

`bin/verify` is the only gate, and CI runs the same script. It checks that the installed engine is the pinned version, then validates and composes every plugin, Base first. Composing fails on any dropped contribution or a second pass that changes anything. After that it runs the plugin tests and the Demo's Go checks: gofmt, vet, build, race tests and govulncheck.

`bin/verify` also fails when a Base checkout is outside the range a plugin declares, and when the pinned engine is outside a plugin's `core` range. The scheduled job below skips the engine range on purpose: it exists to show what the newest release breaks.

A scheduled job runs `bin/verify` every Monday against the newest engine release, so a change in the engine shows up here before it breaks a project.

Versions stay current through [Renovate](renovate.json): it opens pull requests for the engine pin (with the README badge), Bun, the GitHub Actions, which are pinned to commit SHAs, and the Demo's Go modules, and CI runs the full gate on each. [zizmor](https://docs.zizmor.sh/) audits the workflows on every push and pull request, and a finding fails the check.

## Further reading

- [`docs/method-map.md`](docs/method-map.md): which part of the method each file here serves
- [`docs/adr/`](docs/adr/): why the plugins build on the engine and live in one repository
- [`GLOSSARY.md`](GLOSSARY.md): the vocabulary
- [AI-DLC: the AWS post](https://aws.amazon.com/blogs/devops/ai-driven-development-life-cycle/)
- [The AI-DLC method definition](https://prod.d13rzhkk8cj2z0.amplifyapp.com/aidlc.pdf)
- [The engine repository](https://github.com/awslabs/aidlc-workflows)

## License

[MIT](LICENSE). AI-DLC is a method published by AWS; this is an independent project and is not affiliated with or endorsed by AWS.

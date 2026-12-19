# Review invariants

A reviewer checks each of these and reports only defects with a concrete failure. Each line names the failure it prevents.

- **Faithful to the method.** A rule, contribution or doc that contradicts the AI-DLC method definition or the pinned engine's documentation, without saying so, misleads every project that installs it.
- **Additive only.** A plugin never edits or replaces engine files, and every artifact it produces carries its `<plugin>-` prefix; otherwise two plugins collide or the engine drops the content.
- **Anchors exist.** Every contribution targets a stage and an anchor that exist in the pinned engine; a wrong anchor is dropped at compose time and the rule silently never reaches the agent.
- **No drops, idempotent.** `bin/verify` composes every plugin with zero drops and an identical second pass; anything less means part of the plugin is not installed.
- **The base knows no product.** Product names, stacks and vocabulary in `plugins/ddd-hex` make the base unusable for a second product.
- **A factory repeats nothing.** Architecture rules restated in a factory drift from the base; a factory adds only what is specific to its product.
- **Depend by range.** A factory names its base as `<name>@<range>` and never by path, or it cannot move to its own repository.
- **Sensors are deterministic and proven both ways.** A sensor reads only files, uses no network or clock, passes on conforming input and fails on a planted violation; a sensor that cannot fail protects nothing.
- **Tests assert what they claim.** A test that still passes with the rule or guard removed is a defect.
- **Public and honest.** No private names, no secrets, no machine-local paths, and no wording that implies AWS endorses this repository.
- **Claims about the engine are pinned.** A statement about engine behaviour names the engine version it was checked against, because the engine changes often.

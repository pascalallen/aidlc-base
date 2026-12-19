# Build on the official engine through plugins

The official AI-DLC engine already routes stages, enforces gates and keeps the audit record, and it has a supported plugin mechanism. We ship plugins for that engine and pin the engine release we build against, instead of writing our own workflow from the method paper or forking the engine. A reimplementation would drift from the method as the engine evolves and would repeat work the community has done many times.

## Considered options

- **A standalone set of skills and agents that implement the paper.** Easy to read and free of dependencies, but it copies crowded ground and has no upgrade path.
- **A fork of the engine.** Full control, but the engine changes daily and forks are not the supported customisation route.

## Consequences

- The engine is a moving dependency. `.engine-version` pins the release, plugin manifests declare a `core` range, and a scheduled job runs the checks against the newest release so drift is seen early.
- Sensors and plugin tests are TypeScript on Bun because the engine runs them that way.
- Plugin names cannot start with `aidlc-`, which the engine reserves, so the plugins are not named after the repository.

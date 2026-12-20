# Layer deviations are recorded in an allow file that cites an ADR

An existing codebase already laid out in `domain`, `application` and `infrastructure` may import against the direction on purpose, with an ADR. Measured on two such Go codebases, application handlers, listeners and HTTP actions import the messaging interfaces and the transaction-context executor that sit beside their in-process adapters under infrastructure, and many application test files import real adapters because they are integration tests. One codebase gave 108 findings and the other 77. The Base applies its layer rules in full to such code, and the `--root` check in Build and Test exits 1 on any finding, so a Factory built on the Base would fail every build with no way to opt out.

## Decision

The layering tool reads `ddd-hex-layering-allow.json` from the directory it runs in, in sensor mode and in `--root` mode. Each entry names a path glob over the importing file (`from`), an import prefix matched on a path-segment boundary (`import`), an `adr` file that must exist and a non-empty `reason`. A finding an entry matches is reported as allowed, with its ADR, and does not fail. A malformed file fails. An entry citing a missing ADR is a finding on the allow file. In a `--root` scan an entry that matched nothing fails the run and is listed in `unused`; a single file cannot tell, so sensor mode does not report unused entries. Without the file, behaviour is unchanged.

## Considered options

- **A severity switch** (warn instead of fail). It hides new violations along with the recorded ones, and a check that cannot fail protects nothing.
- **A per-Factory override of the contribution.** Impossible: a plugin cannot change another plugin's contribution in engine 2.12.0.
- **Require every adopter to restructure first.** The Base's own rule is to follow an existing structure and record the gap, and a restructure is a project of its own that an Intent may never ask for.

## Consequences

- Every accepted deviation is named, scoped to files and imports, and tied to a decision someone wrote down, so a reviewer can read the full list in one file.
- The unused-entry failure keeps the list from outliving the code it excuses; the cost is that deleting the last import behind an entry fails the next scan until the entry is removed.
- A broad `from` or a short `import` prefix allows more than intended. The rules say never to widen an entry to make new code pass, and review enforces it; the tool cannot.
- The tool matches the glob with the runtime's glob matcher and the import by its text, the same text judgement as ADR 0003.
- Checked against engine 2.12.0: extra keys in a sensor's output are accepted.

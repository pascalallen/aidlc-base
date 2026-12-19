# The layering sensor reads directory names and judges import paths as text

The Base states a dependency direction, and a Sensor checks it. The layering sensor takes a file's layer from the nearest path segment named `domain`, `application` or `infrastructure`, and judges each import by the segments of its path, after resolving relative imports against the importing file's directory. It does not resolve a module graph per language. This works for Go and TypeScript/JavaScript with no toolchain installed, gives the same answer on every run, and stays fast enough to fire on every write.

## Considered options

- **Resolve the module graph per language** (`go list`, the TypeScript compiler API). Exact, but each language needs its toolchain and a configured project, and a sensor that cannot start proves nothing.
- **A language-specific import linter per stack.** Precise rules, but the Base names no stack and every Factory would have to carry one.

## Consequences

- A layer the project does not name by these three directory names is invisible to the sensor. A project with other names gets no findings, and Build and Test reports that no layers were found instead of a pass.
- An import alias or path mapping that hides a layer name (`@infra/db` mapped to the infrastructure directory) is missed. A segment equal to a layer name that is not a layer of this project (a vendored package with an `infrastructure` directory) is a false finding.
- Layers are read only from the path below the project directory (the working directory in sensor mode, the `--root` in scan mode), so a project that sits under a directory named for a layer is not misjudged; a file outside that directory is not checked.
- A relative import is judged by the nearest layer directory of its resolved target below the root, the same rule that gives the importing file its layer, so layers nested inside layers are judged consistently and a target in no layer is not a violation. A non-relative import is judged on its own segments.
- A TypeScript regular-expression literal containing a quote can hide an import that follows it. Imports in comments, in strings and in Go raw strings are ignored; imports inside a template literal's `${}` are read.
- A tree with no layer directories is reported as not checked (`layered_files: 0`, exit 1 in scan mode), never as a pass.
- Another language is one entry in the tool's extractor table; no other change is needed.

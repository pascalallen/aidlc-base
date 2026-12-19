# Keep the base and the example factory in one repository

The engine expects each plugin in its own repository, and an organisation would keep its base apart from each product's factory. We keep the base, one example factory and its demo together here so a reader can see the whole chain, from shared standards to a running product, in one place and one CI run. Each plugin stays self-contained under `plugins/<name>/` and is tagged on its own, so a factory can move to its own repository without changes.

## Consequences

- The factory depends on the base by version range, never by relative path, so the split stays honest.
- Checks compose the factory on top of the base checkout, which is how an external factory author would test against a base.

---
target: code-generation
plugin: ddd-hex
adds:
  consumes:
    - artifact: ddd-hex-domain-model
      required: false
    - artifact: ddd-hex-ports-and-adapters
      required: false
fragments:
  - anchor: before-step:3
    order: 100
---

## fragment: before-step:3

### Step 2b (ddd-hex): Plan the code by layer

Read `ddd-hex-domain-model.md` from the Unit's `functional-design/` record dir and `ddd-hex-ports-and-adapters.md` from its `nfr-design/` record dir when they exist, and build the plan from them.

- List every file the plan creates or changes under its layer: domain, application or infrastructure, with the layer visible in the file's path.
- State the dependency direction in the plan: infrastructure imports application and domain, application imports domain, domain imports nothing outside itself and the standard library.
- Within the Testing Contract's ordering, plan the domain layer first with its tests, then the application handlers with in-memory adapters, then the infrastructure adapters and wiring.
- Check every planned domain and application signature: no adapter, framework, driver or transport type appears in one.

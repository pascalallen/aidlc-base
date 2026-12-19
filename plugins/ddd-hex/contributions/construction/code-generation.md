---
target: code-generation
plugin: ddd-hex
adds:
  sensors:
    - layering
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

Read `ddd-hex-domain-model.md` from the Unit's `functional-design/` record dir and `ddd-hex-ports-and-adapters.md` from its `nfr-design/` record dir when they exist, and build the plan from them. In existing code not laid out in layers, change it in place, follow its structure, and name the gap in the plan as a finding instead of restructuring it, unless the Intent asks for the restructuring.

- List every file the plan creates or changes under its layer: domain, application or infrastructure, with the layer visible in the file's path.
- State the dependency direction in the plan: infrastructure imports application and domain, application imports domain, domain imports only itself, the standard library and the domain libraries the project's rules name.
- Keep the Testing Contract's ordering for when tests are written, and plan the layers in this order inside it: the domain layer and its tests, then the application handlers with in-memory adapters, then the infrastructure adapters and wiring.
- Check every planned domain and application signature: no adapter, framework, driver or transport type appears in one.

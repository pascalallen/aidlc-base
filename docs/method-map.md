# Method map

This map links each concept of the AI-DLC method to the engine stage or mechanism that realises it and to what this repository adds. Statements about the engine were checked against engine 2.12.0. Paths under "Engine" are in the [engine repository](https://github.com/awslabs/aidlc-workflows) at tag `v2.12.0`. Rows marked _inferred_ are the author's reading of the engine, not something its documentation states.

The method comes from the [AI-DLC method definition](https://prod.d13rzhkk8cj2z0.amplifyapp.com/aidlc.pdf) and the [AWS post](https://aws.amazon.com/blogs/devops/ai-driven-development-life-cycle/). The engine's workflow specification adds its own principles: a mandatory halting condition, three compartments per stage and additive extension.

## Concepts

| Concept | What the method says | Where the engine realises it | What this repository adds |
|---|---|---|---|
| Intent | A high-level statement of purpose that starts a piece of work | The `intent-capture` stage writes `intent-statement`; each piece of work gets a record directory `aidlc/spaces/<space>/intents/<date>-<label>/`. `core/aidlc-common/stages/ideation/intent-capture.md` | Nothing; the engine covers it |
| Unit | A cohesive, self-contained piece of work derived from an Intent, loosely coupled so it can be built and deployed on its own | `units-generation` writes `unit-of-work`, its dependencies and its story map; per-Unit stages run `for_each: unit-of-work`. `core/aidlc-common/stages/inception/units-generation.md` | `plugins/ddd-hex/contributions/inception/units-generation.md` plans Units along bounded contexts and gives each aggregate exactly one owning Unit |
| Bolt | The smallest iteration, measured in hours or days, that delivers part or all of one or more Units | `delivery-planning` writes `bolt-plan` from the Unit dependencies; `core/tools/aidlc-bolt.ts` runs the Bolt lifecycle for Construction. `core/aidlc-common/stages/inception/delivery-planning.md` | Nothing; the engine covers it |
| Mob Elaboration | The team reviews and corrects the AI's proposed stories and Units together | `user-stories` runs `mode: mob`, with design, developer and quality agents contributing and a product lead reviewing; the stage protocol, mandatory for every stage, opens an approval gate where people approve or request changes. `core/aidlc-common/stages/inception/user-stories.md` | Nothing; the engine covers it. The Base's Inception contributions run inside these gates |
| Mob Construction | The team validates the AI's designs, code and tests together | _Inferred:_ no stage carries this name. The closest mechanisms are the per-Unit Construction stages, each with an approval gate, and `contract-design`, which produces the contract between Units that different teams build. `core/aidlc-common/stages/inception/contract-design.md` | Nothing; the engine covers it |
| Domain Design | The model of a Unit's business logic, independent of any infrastructure | `domain-design` writes the component catalogue and decisions; `functional-design` writes entities, rules and the functional spec. `core/aidlc-common/stages/inception/domain-design.md`, `core/aidlc-common/stages/construction/functional-design.md` | The core of this repository: `plugins/ddd-hex/contributions/inception/domain-design.md` (context map) and `plugins/ddd-hex/contributions/construction/functional-design.md` (domain model); templates and knowledge in `plugins/ddd-hex/memory/templates/` and `plugins/ddd-hex/knowledge/` |
| Logical Design | The Domain Design extended with the architectural patterns that meet the non-functional requirements | `nfr-requirements` then `nfr-design`, which writes the `*-design` artifacts and `logical-components`. `core/aidlc-common/stages/construction/nfr-design.md` | `plugins/ddd-hex/contributions/construction/nfr-design.md`: ports and adapters, command and query sides, and an ADR per pattern |
| Deployment Unit | Code, configuration and infrastructure as code, tested, deployable as one | _Inferred:_ `infrastructure-design`, then `code-generation` and `build-and-test` in Construction, then `ci-pipeline` and the Operation stages `deployment-pipeline` and `deployment-execution`. `core/aidlc-common/stages/construction/`, `core/aidlc-common/stages/operation/` | `plugins/ddd-hex/contributions/construction/code-generation.md` and `build-and-test.md`: the plan is laid out by layer and the build fails on an import against the dependency direction. Infrastructure and Operation are out of scope: the Base is about application structure |
| Persisted context | Every artifact is stored as context memory that later stages read | The intent record directory, the space's `memory/` rules (organisation, team, project, phase), `knowledge/` and the per-repository `codekb/`. `docs/reference/08-rule-system.md`, `docs/reference/10-knowledge-system.md` | `plugins/ddd-hex/memory/rules.md` and `plugins/ddd-hex/memory/phases/` write into that memory; its artifacts are named `ddd-hex-...` |
| Traceability | Artifacts are linked backward and forward | Nine stages write their own `traceability.json`: `requirements-analysis`, `user-stories`, `domain-design`, `units-generation`, `functional-design`, `nfr-requirements`, `nfr-design`, `infrastructure-design` and `code-generation`; `build-and-test` writes `cross-unit-traceability.md`. The `traceability` sensor checks that file at the gate and `upstream-coverage` checks that deliverables cite the upstream artifacts a stage declares. `core/sensors/aidlc-traceability.md`, `core/sensors/aidlc-upstream-coverage.md` | Nothing; the engine covers it. `consumes` links tie the Base's artifacts to the stages that read them, and its templates add `##` sections the `required-sections` sensor checks |
| Human validation at each step | Human validation acts as a loss function that prunes downstream waste | The approval gate of the stage protocol, with Approve and Request Changes, on stages that run it; a summary confirmation on the design stages, reviewer agents and sensors. `docs/reference/04-stage-protocol.md` | Nothing; the engine covers it. A Base never removes a gate |
| Plans proposed by AI, approved by people | AI proposes a plan, people moderate it, and the plan is refined recursively | _Inferred:_ the composer agent proposes the stage plan and a person approves it; each design stage then writes its own plan with questions before it executes. `core/agents/aidlc-composer-agent.md`; Scopes are pre-approved plans | `plugins/waitlist-factory/` sets a default Scope for its product; the Base adds no Scope |
| Brownfield model elevation | AI elevates an existing system into static and dynamic models | `reverse-engineering` writes the `codekb` artifacts, and later stages consume them when the project is brownfield. `core/aidlc-common/stages/inception/reverse-engineering.md` | Nothing new. The Base's layer rules apply to existing code only by recording a gap, not by restructuring it |
| The three phases | Inception, Construction and Operations | The engine runs five: Initialization, Ideation, Inception, Construction and Operation. Initialization and Ideation are the engine's additions around the method's three. `docs/guide/04-phases-and-stages.md` | The Base contributes to Inception and Construction only; see the diagram below |

## Phases and the stages the Base touches

Stages shown are the ones this repository's contributions target, plus a few neighbours. Stages the Base does not touch and the diagram leaves out (for example `market-research`, `contract-design`, `ci-pipeline` and `environment-provisioning`) sit on the dashed edges. A solid edge is a direct `requires_stage` dependency in the engine; a dashed edge is not a direct dependency: it skips one or more stages, or crosses a phase. Marked stages carry a `ddd-hex` contribution. Initialization, which runs before Ideation, is not shown.

```mermaid
flowchart LR
    subgraph Ideation
        intent["intent-capture"] --> scope["scope-definition"]
    end
    subgraph Inception
        req["requirements-analysis"] --> stories["user-stories"]
        stories -.-> dd["domain-design"]
        dd --> ug["units-generation"]
        ug --> dp["delivery-planning"]
    end
    subgraph Construction
        fd["functional-design"] --> nfrr["nfr-requirements"]
        nfrr --> nfrd["nfr-design"]
        nfrd --> infra["infrastructure-design"]
        infra --> cg["code-generation"]
        cg --> bt["build-and-test"]
    end
    subgraph Operation
        dpl["deployment-pipeline"] --> dex["deployment-execution"]
    end
    scope -.-> req
    dp -.-> fd
    bt -.-> dpl
    classDef touched fill:#d6ecff,stroke:#1f6feb,stroke-width:2px
    class dd,ug,fd,nfrd,cg,bt touched
```

## Not covered

- Operation: no contribution to a deployment or incident stage. A Factory that needs one adds it.
- Replacement of an engine stage. The method's extensibility principle includes replacement; the engine's plugin mechanism, as of 2.12.0, allows additions and new stages only, and a plugin cannot contribute to another plugin's stage.

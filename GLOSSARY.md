# AI-DLC Base

The language of a base AI-DLC plugin and the product factories built on it. Method terms keep the meaning the AWS AI-DLC method definition gives them.

## Method

**AI-DLC**:
The AI-Driven Development Life Cycle: a method in which AI plans and executes while people clarify, validate and approve at every step.
_Avoid_: AI SDLC, agentic SDLC

**Intent**:
A high-level statement of purpose, such as a business goal, a feature or a technical outcome, that starts a piece of work.
_Avoid_: Ticket, request, epic

**Unit**:
A cohesive, self-contained piece of work derived from an Intent, loosely coupled to other Units so it can be built and deployed on its own.
_Avoid_: Epic, module, workstream

**Bolt**:
The smallest iteration of the method, measured in hours or days, that delivers part or all of one or more Units.
_Avoid_: Sprint, iteration

**Mob Elaboration**:
The Inception ritual in which the whole team reviews and corrects the AI's proposed stories and Units together.
_Avoid_: Refinement, grooming

**Mob Construction**:
The Construction ritual in which the team validates the AI's designs, code and tests together.
_Avoid_: Mob programming session

**Gate**:
A point where the workflow stops until a person approves, asks for changes or skips.
_Avoid_: Checkpoint, sign-off

**Domain Design**:
The model of a Unit's business logic, independent of any infrastructure.
_Avoid_: Data model, schema design

**Logical Design**:
The Domain Design extended with the architectural patterns that meet the Unit's non-functional requirements.
_Avoid_: Technical design, architecture doc

## Engine

**Engine**:
The official AI-DLC workflow runtime that routes work through Stages and enforces Gates.
_Avoid_: Framework, harness, runner

**Stage**:
One named step of the Engine's workflow with declared inputs, outputs and a Gate.
_Avoid_: Step, task, phase

**Scope**:
A named selection of Stages sized to a kind of work.
_Avoid_: Profile, mode, workflow type

**Sensor**:
A deterministic check the Engine runs on a Stage's output.
_Avoid_: Linter, validator, guard

**Rule**:
A standing instruction the Engine loads for every Stage, layered from organisation to team to project.
_Avoid_: Guideline, steering, memory

**Contribution**:
An additive change a Plugin makes to a Stage it does not own.
_Avoid_: Overlay, patch, override

## This repository

**Plugin**:
A versioned package of Rules, Contributions, Sensors, Scopes and knowledge that the Engine composes into a project.
_Avoid_: Extension, pack, bundle

**Base**:
The Plugin that carries architecture standards shared by every product.
_Avoid_: Core, foundation, framework

**Factory**:
A Plugin built on the Base that carries one product's stack, vocabulary and defaults.
_Avoid_: Product plugin, overlay, template

**Demo**:
The example product a Factory produced, kept with the full record of its run.
_Avoid_: Sample, showcase

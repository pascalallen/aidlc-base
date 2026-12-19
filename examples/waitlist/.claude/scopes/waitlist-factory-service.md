---
name: waitlist-factory-service
plugin: waitlist-factory
depth: Standard
keywords:
  - waitlist
  - small service
description: Design and build the waitlist service end to end, without ideation or operation
skeleton: off
runner: true
---

# waitlist-factory-service scope

The default Scope for building the waitlist service. It runs the stages that design and build one small Go service: requirements, domain design, Units, delivery planning, functional design, NFR requirements and design, code generation, and build and test. Ideation and Operation are skipped because the Intent arrives already framed and this Scope does not deploy the service.

## Membership

Initialization, requirements analysis, domain design, units generation, delivery planning, functional design, NFR requirements, NFR design, code generation, and build and test run. Every other stage is skipped.

## Testing

The Scope sets no test methodology. The Testing Contract is resolved per project; see the plugin README.

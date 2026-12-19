# Ports and Adapters

## Ports

Each port: its name, whether it is driving (a use case the outside calls) or driven (a dependency the core calls), the layer that declares it, and its operations.

## Adapters

Each adapter: the port it implements, the external dependency or caller it wraps, and how it translates between that dependency's format and the domain.

## Command and Query Sides

The commands and queries of this Unit with their handlers, the store each side uses, and how domain events are dispatched after a change is persisted.

## Non-Functional Requirements

Each non-functional requirement (`NFRx.y`) of this Unit and the port, adapter, handler or aggregate where it is met.

## Decisions

One ADR per architectural pattern chosen for this Unit, each with Context, Decision, Consequences and Alternatives Rejected.

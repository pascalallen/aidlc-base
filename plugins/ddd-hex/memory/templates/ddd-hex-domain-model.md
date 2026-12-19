# Domain Model

## Bounded Context

The bounded context this Unit belongs to, and the part of it the Unit owns.

## Aggregates

Each aggregate the Unit owns: its root, the entities and value objects inside it, and its invariants, one checkable sentence each with the business rule (`BRx.y`) it enforces.

## Value Objects

Each value object: its attributes, what makes it valid, and that it is compared by value.

## Commands

Each command: its name in the imperative, its inputs, the aggregate it changes, the invariants it checks, the events it raises and its typed failures.

## Queries

Each query: its name, its inputs, the data it returns and the query port it reads through.

## Domain Events

Each event: its name in the past tense, the aggregate that raises it, its payload and who reacts to it.

## Repositories

One repository interface per aggregate root, with each operation it offers.

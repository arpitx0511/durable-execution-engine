# Durable Execution Engine (Go)

This project implements a lightweight durable workflow execution engine inspired by Temporal, Cadence and Azure Durable Functions.

## Features

- Durable step execution with memoization
- SQLite-backed persistence
- Parallel step support with errgroup
- Crash-safe workflow resumption
- Generic step API
- Logical clock sequence tracking

## Architecture

Each workflow runs inside a durable Context.

Every side-effect must be wrapped using:

```go
engine.Step(ctx, "id", func() (T, error))

---
name: arquitectura-index
description: Packages, contracts, dependencies and configuration.
---

# Architecture

Packages, contracts, dependencies and configuration.

**Source of truth:** [02-arquitectura.md](../../docs/specs/02-arquitectura.md)

## Focus

- A small terminal program: everything is in memory.
- Only `internal/decider` imports `exp/classifier`.
- The pinned ADK version, and no other direct dependencies.
- The API key is the only configuration.

## Related

- [Decision gate](../puerta/index.md)
- [Agent and tools](../agente/index.md)

Back to the [vault index](../index.md).

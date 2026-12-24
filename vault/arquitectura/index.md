---
name: arquitectura-index
description: Packages, contracts, configuration, storage and dependencies.
---

# Architecture

Packages, contracts, configuration, storage and dependencies.

**Source of truth:** [02-arquitectura.md](../../docs/specs/02-arquitectura.md)

## Focus

- Package boundaries: only `internal/decider` imports `exp/classifier`.
- The pinned ADK version and plan B if the technical spike fails.
- Startup validation of the configuration.
- Atomic, idempotent merges in memory and Firestore.

## Related

- [Decision gate](../puerta/index.md)
- [Deployment](../despliegue/index.md)

Back to the [vault index](../index.md).

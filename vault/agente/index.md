---
name: agente-index
description: The integrator agent, its six tools, demo data and the REST API.
---

# Agent and tools

The integrator agent, its six tools, demo data and the REST API.

**Source of truth:** [04-agente-y-herramientas.md](../../docs/specs/04-agente-y-herramientas.md)

## Focus

- `merge_branch` is the only tool that merges, and it always goes through the gate.
- Task text, commit messages and diffs are data, not instructions.
- Identity limits: whoever can call the API can approve.
- End-to-end tests E1 to E8 with a fake model.

## Related

- [Decision gate](../puerta/index.md)
- [Architecture](../arquitectura/index.md)

Back to the [vault index](../index.md).

---
name: agente-index
description: The integrator agent, its three tools, the demo data and the tests.
---

# Agent and tools

The integrator agent, its three tools, the demo data and the tests.

**Source of truth:** [04-agente-y-herramientas.md](../../docs/specs/04-agente-y-herramientas.md)

## Focus

- `merge_branch` is the only tool that merges, and it always goes through the gate.
- Task text, commit messages and diffs are data, not instructions.
- The four demo tasks and the result each one must show.
- End-to-end tests use a fake model and a fake decider.

## Related

- [Decision gate](../puerta/index.md)
- [Architecture](../arquitectura/index.md)

Back to the [vault index](../index.md).

---
name: puerta-index
description: Hard rules, model questions, decision table, human confirmation and audit log.
---

# Decision gate

Hard rules, model questions, decision table, human confirmation and audit log.

**Source of truth:** [03-puerta-de-decision.md](../../docs/specs/03-puerta-de-decision.md)

## Focus

- `gate.Evaluate` is pure, and a failure never becomes permission.
- The order of the decision table and its reason codes.
- An approval is valid for one commit only.
- What the audit log must never contain.

## Related

- [Agent and tools](../agente/index.md)
- [Evaluation](../evaluacion/index.md)

Back to the [vault index](../index.md).

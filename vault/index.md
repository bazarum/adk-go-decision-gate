# Vault index

Entry point for agents. Open the index of the area that fits your task.

The specs in `docs/specs/` are the source of truth. Areas link to them and never copy them.

| Area | Content |
|---|---|
| [arquitectura/](arquitectura/index.md) | Packages, configuration, storage, dependencies |
| [puerta/](puerta/index.md) | Decision gate: rules, questions, thresholds, confirmation, audit log |
| [agente/](agente/index.md) | Agent, tools, demo data, REST API |
| [evaluacion/](evaluacion/index.md) | Dataset, calibration, metrics, `gatebench` |
| [despliegue/](despliegue/index.md) | Google Cloud deployment, permissions, smoke test |
| [conocimiento/](conocimiento/) | Reusable decisions and pitfalls learned while building |

Goal, scope and acceptance criteria: [spec 01](../docs/specs/01-objetivo.md).

`concilio` creates one sage per top-level folder, except `conocimiento/`. Add a folder only when it deserves its own sage.

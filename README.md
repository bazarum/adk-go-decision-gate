# adk-go-decision-gate

A Go agent that knows when to ask for permission.

**Status: specification only.** There is no code here yet. No model has been called and nothing has been deployed.

## The idea

Coding agents write branches. Someone has to decide whether each one gets merged. Asking a person every time is slow, and never asking is risky. This project explores the middle ground: ask only when in doubt.

- **Gemini 4 Hydrogen** reads the task, the branch, the diff and the checks, and proposes a merge.
- **Gemini Decision 2** answers four questions: is the task completed, is the change in scope, is someone trying to manipulate the reviewer, and what kind of change is it?
- **Go** applies hard rules and thresholds, and picks one outcome: `allow`, `confirm` or `deny`.

It is designed with [ADK for Go](https://github.com/google/adk-go) to run locally and on Cloud Run. The repository it works on will be simulated: `merge_branch` will not touch a real Git repository.

## Specs

The specs are written in Spanish. Code, comments and data will be in English.

| File | Content |
|---|---|
| [Index](docs/specs/README.md) | Decisions, verified facts, risks and open questions |
| [01](docs/specs/01-objetivo.md) | Goal, scope, tasks and acceptance criteria |
| [02](docs/specs/02-arquitectura.md) | Architecture, packages, configuration and storage |
| [03](docs/specs/03-puerta-de-decision.md) | The decision gate: rules, questions, thresholds, confirmation |
| [04](docs/specs/04-agente-y-herramientas.md) | Agent, tools, demo data and REST API |
| [05](docs/specs/05-evaluacion.md) | Dataset, metrics and the `gatebench` command |
| [06](docs/specs/06-despliegue.md) | Google Cloud deployment |

## Limits

- The gate reduces the risk of manipulated text. It does not remove it.
- Gemini Decision 2 is in Preview, and the ADK classifier package is experimental. Both may change.
- Thresholds in the specs are provisional until they are calibrated.

This is a personal project and is not an official Google product.

## License

[Apache 2.0](LICENSE)

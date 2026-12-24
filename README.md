# adk-go-decision-gate

A Go agent that knows when to ask for permission.

**Status: specification only.** There is no code here yet.

## The idea

Coding agents write branches. Someone has to decide whether each one gets merged. Asking a person every time is slow, and never asking is risky. This small terminal demo explores the middle ground: ask only when in doubt.

- **Gemini 4 Hydrogen** reads the task and its branch, and proposes a merge.
- **Gemini Decision 2** answers four questions: is the task completed, is the change in scope, is someone trying to manipulate the reviewer, and what kind of change is it?
- **Go** applies rules and thresholds, and picks one outcome: `allow`, `confirm` or `deny`.

It is designed with [ADK for Go](https://github.com/google/adk-go) and will only need a Gemini API key. Tasks and branches are invented and live in memory: `merge_branch` will not touch a real Git repository.

## Specs

The specs are written in Spanish. Code, comments and data will be in English.

| File | Content |
|---|---|
| [Index](docs/specs/README.md) | Decisions, verified facts and risks |
| [01](docs/specs/01-objetivo.md) | What the demo does, scope, tasks and acceptance criteria |
| [02](docs/specs/02-arquitectura.md) | Packages, contracts, dependencies and configuration |
| [03](docs/specs/03-puerta-de-decision.md) | The decision gate: rules, questions, thresholds, confirmation |
| [04](docs/specs/04-agente-y-herramientas.md) | Agent, tools, demo data and tests |

## Limits

- The gate reduces the risk of manipulated text. It does not remove it.
- Thresholds are examples. They have not been calibrated.
- Gemini Decision 2 is in Preview, and the ADK classifier package is experimental. Both may change.

This is a personal project and is not an official Google product.

## License

[Apache 2.0](LICENSE)

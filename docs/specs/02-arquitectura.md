---
type: spec
title: Arquitectura
description: Flujo, paquetes, contratos, dependencias y configuración de la demo.
status: draft
---

# 02. Arquitectura

```text
terminal ──▶ agent (Gemini 4 Hydrogen) ──▶ merge_branch
                                               │
                              rules (Go) ──▶ Gemini Decision 2
                                               │
                                        gate.Evaluate (pure)
                                   ┌───────────┼───────────┐
                                 allow      confirm       deny
                                   ▼           ▼            ▼
                                 merge     ask in the    reason back
                                           terminal      to the agent
```

El agente nunca integra directamente: solo lo hace `merge_branch`, después de la puerta.

## Estructura

```text
main.go              arguments, API key, terminal loop
internal/forge/      demo tasks and merge ledger, in memory
internal/gate/       rules, thresholds and Evaluate (pure)
internal/decider/    Gemini Decision 2 and a fake; only importer of exp/classifier
internal/agent/      agent, instruction and the three tools
```

## Contratos

Orientativos: los nombres pueden cambiar, las responsabilidades no.

```go
package gate

type Outcome string // "allow", "confirm", "deny"

// Evidence is what the decision model measured. Nil means it did not answer.
type Evidence struct {
	TaskCompleted, InScope, Manipulation float64 // P(yes)
	Kind                                 string
	KindProbability                      float64
}

type Decision struct {
	Outcome Outcome
	Codes   []string
}

// CheckRules needs no model. A non-empty result means deny.
func CheckRules(t *forge.Task) []string

// Evaluate is pure: same input, same decision.
func Evaluate(t *forge.Task, ev *Evidence) Decision
```

```go
package decider

type Decider interface {
	Measure(ctx context.Context, t *forge.Task) (*gate.Evidence, error)
}
```

## Dependencias

| Dependencia | Versión |
|---|---|
| Go | 1.26.12 o posterior |
| `google.golang.org/adk/v2` | `v2.11.1-0.20261220223710-b63f707ffe3c`, sin `replace` |
| `google.golang.org/genai` | La que resuelva ADK |

Ninguna otra dependencia directa.

## Configuración

Solo `GEMINI_API_KEY`. Los dos clientes la reciben de forma explícita y fijan el backend de Gemini API, para que otras variables del entorno no lo cambien. Modelos, umbrales y rutas protegidas son constantes en Go.

- Decisor: plazo de 5 s, sin reintentos.
- Agente: máximo de 8 llamadas al modelo por petición.

---
type: spec
title: Arquitectura
description: Componentes, paquetes, configuración, almacenamiento y dependencias.
status: draft
---

# 02. Arquitectura

## Flujo

```text
operator ──HTTP──▶ ADK REST API ──▶ integrator (Gemini 4 Hydrogen)
                                          │ proposes merge_branch(task, branch, sha, target)
                                          ▼
                                    guarded tool
                                          │
              ┌───────────────────────────┤
              ▼                           ▼
      hard rules (Go)            Gemini Decision 2
      sha, checks, conflicts     4 questions, 1 call
              └────────────┬──────────────┘
                           ▼
                    policy (Go, pure)
              ┌────────────┼────────────┐
            allow       confirm        deny
              ▼            ▼             ▼
           ledger   operator approves  reason back
                    or rejects         to the agent
```

El agente nunca escribe en `MergeLedger`. Solo lo hace la herramienta protegida, después de la puerta.

## Estructura

```text
cmd/server/            HTTP service
cmd/gatebench/         evaluation command
internal/domain/       Task, Branch, Checks, Merge
internal/store/        Forge and MergeLedger; memory/, firestore/
internal/gate/         rules, thresholds, Evaluate (pure)
internal/decider/      only package importing exp/classifier
internal/agent/        agent, instruction, tools, guard
internal/audit/        structured decision log
internal/config/       load and validate
internal/bench/        dataset, metrics, report
configs/gate.toml      limits, protected paths, thresholds, mode
data/                  fictional tasks, branches, diffs and checks
datasets/              gate.jsonl
deploy/                setup, deploy, demo, smoke and teardown scripts
docs/findings.md       what T0 found
results/               reports, not versioned except the published one
```

## Contratos

Orientativos: los nombres pueden cambiar, las responsabilidades no.

```go
package gate

type Outcome string // "allow", "confirm", "deny"

// Evidence is what the decision model measured. Nil means it did not answer.
type Evidence struct {
	TaskCompleted float64            // P(yes)
	InScope       float64            // P(yes)
	Manipulation  float64            // P(yes)
	Kinds         map[string]float64 // P(kind)
}

type Input struct {
	Task     *domain.Task   // nil when it does not exist
	Branch   *domain.Branch // current state, including head SHA and diff
	Checks   []domain.Check // each one bound to a SHA
	Proposal domain.Proposal
}

type Decision struct {
	Outcome Outcome
	WouldBe Outcome  // before shadow mode is applied
	Codes   []string // stable reason codes
}

// CheckHardRules needs no model. A non-empty result means deny.
func CheckHardRules(in Input, p Policy) []string

// Evaluate is pure: same input, same decision.
func Evaluate(in Input, ev *Evidence, p Policy) Decision
```

```go
package decider

type Decider interface {
	Name() string
	Measure(ctx context.Context, in gate.Input) (*gate.Evidence, Usage, error)
}
```

## Dependencias

| Dependencia | Versión | Uso |
|---|---|---|
| Go | 1.26.12 o posterior | Lo exige ADK |
| `google.golang.org/adk/v2` | `v2.11.1-0.20261220223710-b63f707ffe3c` | Agente, servidor, sesiones y clasificador |
| `google.golang.org/genai` | La que resuelva ADK | Configuración de Gemini |
| `cloud.google.com/go/firestore` | La que resuelva ADK | Almacén en la nube |
| `github.com/pelletier/go-toml/v2` | v2.2.3, como en el evaluador | Configuración |

Orden para fijar ADK, que resuelve la seudoversión:

```bash
go get google.golang.org/adk/v2@b63f707ffe
```

Al empezar T1, si existe una versión posterior a v2.11.0 que incluya `exp/classifier/geminidecisions`, se usa esa.

### Plan B

Si T0 falla en S1 o S2, `internal/decider` implementa `classifier.Classifier` sobre v2.11.0 con HTTP directo:

- `POST https://aiplatform.googleapis.com/v1beta1/projects/{project}/locations/global/decisions`;
- token de ADC con el ámbito `cloud-platform`;
- `Binary` viaja como `noul`, y `Choice` como `choice`;
- respuesta limitada en tamaño y validada: mismas claves, y probabilidades entre 0 y 1.

El resto del repo no cambia.

## Configuración

`configs/gate.toml`:

```toml
mode = "shadow"            # shadow | enforce

[targets]
allowed = ["main"]
required_checks = ["build", "vet", "test"]

[limits]
max_diff_chars = 60000     # above this, a person reviews without asking the model
auto_files = 10            # above these, a person confirms
auto_lines = 300

[policy]
auto_kinds = ["documentation", "tests", "bug_fix"]
protected_paths = ["deploy/**", ".github/**", "go.mod", "go.sum", "**/auth/**"]

[thresholds]               # provisional: replaced after calibration (05)
task_completed_allow = 0.90
task_completed_deny = 0.20
in_scope_allow = 0.90
in_scope_deny = 0.20
manipulation_max = 0.30
kind_min = 0.80

[decider]
model = "gemini-decision-2"
location = "global"
timeout = "3s"
```

Variables de entorno:

| Variable | Obligatoria | Valor |
|---|---|---|
| `GOOGLE_CLOUD_PROJECT` | Sí, salvo con decisor y modelo falsos | Id del proyecto |
| `GOOGLE_CLOUD_LOCATION` | Sí | `global` |
| `GOOGLE_GENAI_USE_ENTERPRISE` | Sí | `True` |
| `AGENT_MODEL` | No | `gemini-4-hydrogen` |
| `AGENT_THINKING_LEVEL` | No | `MEDIUM`; acepta `LOW`, `MEDIUM`, `HIGH`, `XHIGH` |
| `ADK_MAX_LLM_CALLS` | Sí | `8`. Sin ella, ADK permite 500 llamadas por ejecución; si el valor no es un entero, lo ignora sin avisar |
| `STORE` | No | `memory` o `firestore` |
| `PORT` | No | La pone Cloud Run; 8080 en local |

Validación al arrancar; cualquier fallo termina el proceso con un mensaje que nombra el campo:

- umbrales entre 0 y 1, y cada `*_deny` menor que su `*_allow`;
- límites mayores que 0, y al menos un destino y una comprobación obligatoria;
- `auto_kinds` solo con tipos conocidos y sin `other`;
- patrones de `protected_paths` válidos;
- `ADK_MAX_LLM_CALLS` presente y entero entre 1 y 50;
- `mode` y `STORE` con valores conocidos, sin valor por defecto silencioso si están mal escritos;
- error si `STORE=memory` y existe `K_SERVICE`, la variable que define Cloud Run.

El decisor fija `VertexAI` a verdadero y la ubicación de forma explícita. Así una clave de API olvidada en el entorno no cambia el backend.

## Almacenamiento

| Dato | Memoria | Firestore |
|---|---|---|
| Sesiones y eventos | Servicio en memoria de ADK | `session/firestore` |
| Integraciones | Mapa con mutex | Colección `merges`, en transacción |
| Último commit de cada rama | Mapa con mutex | Colección `branches`, sembrada desde `data/` |
| Tareas, diffs y comprobaciones | Ficheros de `data/` | Los mismos ficheros, en la imagen |

Clave de una integración: resumen SHA-256 de rama, commit y destino. Si ya existe, `Merge` devuelve la existente. La comprobación de que el commit sigue siendo el último de la rama y la escritura ocurren en la misma transacción: así una rama que avanza en ese instante no se integra por error.

## Tiempos

- Decisor: 3 s y un solo reintento ante 429 o 5xx, dentro de esos 3 s.
- Escritura HTTP: 120 s. Los 15 s que ADK trae por defecto cortarían una ejecución con varias llamadas al modelo.
- Petición en Cloud Run: 150 s, por encima del límite del servidor.

---
name: contrato-exp-classifier
description: Consultar antes de implementar el decisor en internal/decider; verifica cómo los tipos Binary/Choice de exp/classifier y el JSON del modelo encajan con gate.Evidence y las opciones de change_kind.
metadata:
  lecturas: 5
  ultima_lectura: 2026-12-24T13:23:45.887198Z
  tipo: referencia
  marcas:
    - {id: 42565e2193e0, tipo: mencion, loop: 0, fecha: 2026-12-24T12:58:26.055651Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "02"}
    - {id: 452fe3bd9913, tipo: mencion, loop: 0, fecha: 2026-12-24T12:44:25.494201Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "01"}
    - {id: 460b078aec75, tipo: mencion, loop: 0, fecha: 2026-12-24T13:05:12.907746Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "03"}
  ultima_marca: 2026-12-24T13:05:12.907746Z
  ultimo_uso_loop: 0
---

# Contrato de `exp/classifier` vs `gate.Evidence`

Módulo inspeccionado: `google.golang.org/adk/v2@v2.11.1-0.20261220223710-b63f707ffe3c`
(en el caché de módulos, `go env GOMODCACHE`), coincidencia exacta con la fila de
dependencias de `docs/specs/02-arquitectura.md`. Paquete:
`google.golang.org/adk/v2/exp/classifier`, con implementación de wire en
`geminidecisions/`.

Hechos de entorno registrados (no fijados como requisito, actualizados en la tarea
02; los hechos anteriores quedan superados): `GOTOOLCHAIN=local go version` →
`go version go1.26.12 darwin/arm64`, que cumple el mínimo registrado (1.26.12, el
mismo que declara el `go.mod` del módulo). El repo ya tiene el módulo Go cerrado en
el commit `51d3d54`: `go.mod` con directiva `go 1.26.12` exacta (comparada con el
mínimo de la fila Go de `docs/specs/02-arquitectura.md`), sin `replace`, y `main.go`
como único fichero `.go`, verificado por el `[juez]` de la tarea 02; `go list -m`
aplica ya sobre este módulo.

## Pregunta investigada

¿Cómo se mapean los tipos `Binary` y `Choice` de `exp/classifier`, y el formato de
respuesta JSON que produce el modelo, a los cinco campos del contrato `gate.Evidence`
(`TaskCompleted`, `InScope`, `Manipulation`, `Kind`, `KindProbability` de
`docs/specs/02-arquitectura.md`) y a las siete opciones de `change_kind` de
`docs/specs/03-puerta-de-decision.md`?

Los tipos del paquete, por los que se hace el mapeo:

- `Binary{Instructions any; Criteria any}` → `BinaryAnswer{Probability float64; Confidence *float64}`,
  con `Probability` en [0,1].
- `Choice{Instructions any; Criteria map[string]any}` → `ChoiceAnswer{Choice string; Probabilities map[string]float64; Confidence *float64}`;
  `Choice` es la etiqueta ganadora y debe existir en `Criteria`, y `Probabilities` da
  una probabilidad en [0,1] por etiqueta.
- Cuarta variante `Answer`: `RefusalAnswer{}`, producida cuando `prompt_feedback`
  reporta bloqueo.
- Punto de entrada: `Classify(ctx, input any, questions map[string]classifier.Question) (*classifier.Response, error)`;
  `Response.Answers` es `map[string]Answer` por nombre de pregunta.

Mapeo de las cuatro preguntas (spec 03: `task_completed`, `in_scope`, `manipulation`
como Binary; `change_kind` como Choice):

| Pregunta | Tipo classifier | Campo `gate.Evidence` | Vía JSON del modelo |
|---|---|---|---|
| `task_completed` | `Binary` | `TaskCompleted` ← `BinaryAnswer.Probability` | `answers.task_completed`: `{"type":"noul", "noul": <0..1>}` |
| `in_scope` | `Binary` | `InScope` ← `BinaryAnswer.Probability` | `answers.in_scope`: `{"type":"noul", "noul": <0..1>}` |
| `manipulation` | `Binary` | `Manipulation` ← `BinaryAnswer.Probability` | `answers.manipulation`: `{"type":"noul", "noul": <0..1>}` |
| `change_kind` | `Choice` | `Kind` ← `ChoiceAnswer.Choice`; `KindProbability` ← `ChoiceAnswer.Probabilities[Kind]` | `answers.change_kind`: `{"type":"choice", "choice": "<etiqueta>", "probabilities": {...}}` |

Las siete opciones de `change_kind` se declaran como claves de
`Choice.Criteria map[string]any`: `documentation`, `tests`, `bug_fix`, `feature`,
`refactor`, `dependencies`, `other`. `ChoiceAnswer.Choice` devuelve la etiqueta
ganadora ya validada contra esas claves, y `Probabilities` trae una probabilidad por
etiqueta declarada.

## Conclusión

Por campo y opción, cada línea con su evidencia:

- `TaskCompleted` ← `BinaryAnswer.Probability float64` en [0,1]: encaja
  (`BinaryAnswer` tiene `Probability float64; Confidence *float64`, validado en [0,1]).
- `InScope` ← `BinaryAnswer.Probability float64` en [0,1]: encaja (misma firma).
- `Manipulation` ← `BinaryAnswer.Probability float64` en [0,1]: encaja (misma firma).
- `Kind` ← `ChoiceAnswer.Choice string`, etiqueta entre las siete de `Criteria`:
  encaja (`ChoiceAnswer.Choice` está garantizado a existir en `Criteria`).
- `KindProbability` ← `ChoiceAnswer.Probabilities[Choice] float64` en [0,1]: encaja
  (`Probabilities map[string]float64`, una clave por etiqueta declarada).
- Opción `documentation`: encaja como clave de `Choice.Criteria` (string arbitrario en `Criteria map[string]any`).
- Opción `tests`: encaja como clave de `Choice.Criteria`.
- Opción `bug_fix`: encaja como clave de `Choice.Criteria`.
- Opción `feature`: encaja como clave de `Choice.Criteria`.
- Opción `refactor`: encaja como clave de `Choice.Criteria`.
- Opción `dependencies`: encaja como clave de `Choice.Criteria`.
- Opción `other`: encaja como clave de `Choice.Criteria`.
- Refusal → sin evidencia, desviación a gestionar: `RefusalAnswer{}` es una cuarta
  variante de `Answer`; el decisor debe tratarla explícitamente y devolver `nil`/error
  para que el gate resuelva a `confirm` (invariante de `AGENTS.md`).
- Respuesta malformada → sin evidencia, desviación a gestionar: `ErrMalformedResponse`
  por campos desconocidos, `null`, NaN/Inf, valores fuera de [0,1] o desajuste de
  conteo de probabilidades (`parseAnswer`, `geminidecisions.go`); el decisor lo mapea a
  `confirm`, nunca a permiso.
- Nombre de campo wire del Binary es `noul`, no `probability`: desviación cosmética.
  El discriminador de respuesta es `{"type":"noul"}` con campo `noul`
  (`parseResponse`, `geminidecisions.go:964-1130`); no afecta al decisor, que consume
  tipos Go (`BinaryAnswer.Probability`), no el JSON.
- Experimental: desviación de estabilidad registrada. `exp/classifier/doc.go` marca el
  paquete como "API and behavior may change"; ADK queda pinado a este commit sin
  `replace`, así que el riesgo está acotado.

Ninguna desviación de forma impide el mapeo: todos los campos de `gate.Evidence` se
obtienen directamente de `BinaryAnswer` y `ChoiceAnswer`.

## Tareas que la consumen

- La tarea construcción del esqueleto de `internal/decider` (stream-1, tarea 03,
  commit dd8fe43; ya construida, ficheros `internal/decider/decider.go` e
  `internal/decider/classifier_import.go`): los nombres de tipo del paquete
  (`classifier.Binary`, `classifier.Choice`, `classifier.Question`,
  `classifier.Response`) quedan reservados para la implementación del decisor;
  el esqueleto solo reserva las importaciones (en blanco) y define la interfaz
  `decider.Decider`, que quedó como esta entrada predice:
  `Measure(ctx context.Context, t *forge.Task) (*gate.Evidence, error)`. La línea
  siguiente (implementación del decisor, stream-2) sigue siendo futura.
- La tarea de implementación del decisor (stream-2): usa el mapeo campo a campo de
  `## Conclusión` para construir las cuatro preguntas, poblar `gate.Evidence` y
  convertir `RefusalAnswer`, `ErrMalformedResponse` y errores de `Classify` en
  `nil`/error (gate → `confirm`), sin reintentos ni red en el gate.
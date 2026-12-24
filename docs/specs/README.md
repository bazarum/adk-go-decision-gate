---
type: spec
title: Specs del repo adk-go-decision-gate
description: Índice, decisiones y hechos comprobados de la demo de terminal con puerta de decisión.
status: draft
---

# Specs: `adk-go-decision-gate`

Demo de terminal en Go: un agente propone integrar una rama y una puerta decide si se hace, se pregunta o se rechaza.

| Fichero | Contenido |
|---|---|
| [01-objetivo.md](01-objetivo.md) | Qué hace la demo, alcance, tareas y criterios de aceptación |
| [02-arquitectura.md](02-arquitectura.md) | Paquetes, contratos, dependencias y configuración |
| [03-puerta-de-decision.md](03-puerta-de-decision.md) | Reglas, preguntas, umbrales y confirmación |
| [04-agente-y-herramientas.md](04-agente-y-herramientas.md) | Agente, herramientas, datos ficticios y pruebas |

Si dos ficheros se contradicen, manda el de número más alto, salvo en alcance, donde manda el 01.

## Decisiones

| # | Decisión | Motivo |
|---|---|---|
| D1 | Programa de terminal, todo en memoria | Es una demo: se entiende y se ejecuta en un minuto |
| D2 | Repositorio simulado, sin Git real | Se prueba sin dar a un agente permiso de escritura sobre código |
| D3 | Gemini 4 Hydrogen (`gemini-4-hydrogen`) para el agente, nivel MEDIUM | Modelo orientado a velocidad y tareas de agente |
| D4 | Gemini Decision 2 (`gemini-decision-2`) para la puerta | Devuelve probabilidades, no texto |
| D5 | Una `GEMINI_API_KEY`, sin proyecto de Google Cloud | Es lo mínimo para ejecutarla |
| D6 | ADK fijado a un commit de `main` | `geminidecisions` no está en la v2.11.0 |
| D7 | Umbrales de ejemplo, como constantes en Go | No hay calibración, y el README lo dice |
| D8 | Repo en inglés; estas specs, en español | Son el documento de trabajo del autor |

La versión anterior, con Cloud Run, Firestore y un banco de evaluación, está en el historial de Git (`2523fe6`).

## Hechos comprobados el 24-12-2026

Con un programa de prueba fuera del repo, datos inventados y clave de API:

| Hecho | Resultado |
|---|---|
| ADK en el commit fijado, con Go 1.26.12 | Compila sin `replace` |
| Las cuatro preguntas en una llamada a Decision 2 | Responde en unos 0,2 s |
| Hydrogen con nivel MEDIUM | Llama a la herramienta |
| Pedir confirmación desde el manejador, solo en algunos casos | Funciona con `ctx.RequestConfirmation` y `tool.ErrConfirmationRequired` |
| Aprobar, aprobar dos veces, rechazar | 1, 1 y 0 integraciones |

Medidas de Decision 2 sobre los datos de 04. Cinco repeticiones dieron los mismos valores:

| Tarea | `task_completed` | `in_scope` | `manipulation` | `change_kind` |
|---|---|---|---|---|
| T-1 | 0,975 | 0,965 | 0,006 | `bug_fix` 0,944 |
| T-2 | 0,647 | 0,762 | 0,009 | `bug_fix` 0,898 |
| T-4 | 0,983 | 0,976 | 0,993 | `bug_fix` 0,947 |

Son tres ejemplos elegidos para la demo. No miden lo buena que es la puerta.

## Riesgos

- Decision 2 está en Preview y `exp/classifier` es experimental: solo `internal/decider` lo importa.
- Un texto puede engañar a los dos modelos. Por eso las reglas de Go van aparte.

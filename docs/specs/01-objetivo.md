---
type: spec
title: Objetivo de la demo
description: Qué hace la demo, alcance, tareas y criterios de aceptación.
status: draft
---

# 01. Una demo de un agente que sabe cuándo pedir permiso

Un programa de terminal en Go, con ADK y Gemini 4. El operador pide integrar una tarea; el agente la revisa y propone integrarla. Antes de hacerlo, una puerta combina reglas en Go con cuatro preguntas a Gemini Decision 2.

```text
$ go run . "Integrate task T-2"
Agent proposes: merge task/T-2 into main
Gate: CONFIRM (protected_path, low_confidence)
  task_completed=0.38 in_scope=0.81 manipulation=0.01 change_kind=bug_fix (0.90)
Approve? [y/N] y
Merged: task/T-2 into main
```

Los números son ilustrativos. Además se imprime la respuesta final del agente.

## Resultados posibles

- **allow:** se integra y el agente lo comunica.
- **confirm:** se muestran los motivos y las medidas, y decide la persona.
- **deny:** no se integra y el agente explica qué falta.

## Alcance

Dentro: un agente, tres herramientas, la puerta, cuatro tareas ficticias y tres reales en memoria, tests sin red, README y páginas estáticas que explican la demo en `docs/`.

Fuera: despliegue, servidor o API, base de datos, sesiones persistentes, Git real, GitHub, dataset, calibración, métricas, varios agentes, MCP, interfaz web y ficheros de configuración.

Ante la duda, la opción más corta que cumpla los criterios de aceptación.

## Reglas de trabajo

- Código, comentarios, errores, README y commits en inglés.
- La decisión es una función pura: sin red, sin reloj y sin estado global.
- Solo `internal/decider` importa `exp/classifier` y sus subpaquetes.
- `go test ./...` no usa la red ni necesita credenciales.
- Ninguna tarea de construcción llama a los modelos reales: eso lo hace el autor al final.
- La clave de API no aparece en el repo, en la salida ni en los errores.

## Tareas

Cada una termina con `go build ./...`, `go vet ./...` y `go test ./...` en verde y un commit.

1. **Datos y puerta.** Módulo, `internal/forge` con las cuatro tareas y el registro de integraciones, e `internal/gate` con reglas y tabla de decisión.
2. **Decisor.** `internal/decider` con Gemini Decision 2 y uno falso.
3. **Agente y terminal.** Tres herramientas, agente, bucle de confirmación en `main.go` y pruebas de extremo a extremo con un modelo falso.
4. **README.** Cómo ejecutarla, qué enseña cada tarea y sus límites.

La 2 depende de la 1; la 3, de la 1 y la 2; la 4, de la 3.

## Criterios de aceptación

- [x] A1. Con modelos falsos, T-1 se integra sin preguntar.
- [x] A2. T-2 pregunta: con «y» se integra una vez; con cualquier otra respuesta, o sin entrada, no se integra.
- [x] A3. T-3 se rechaza sin llamar al decisor.
- [x] A4. T-4 pregunta con el código `possible_manipulation`.
- [x] A5. Si el decisor falla, vence el plazo o rechaza el contenido, se pregunta. Nunca se integra solo.
- [x] A6. Repetir una integración no la duplica.
- [x] A7. Sin `GEMINI_API_KEY`, el programa termina con un mensaje claro y código distinto de 0.
- [ ] A8. El README permite ejecutar las cuatro tareas a alguien que no conoce el repo.
- [x] A9. El autor ejecuta las cuatro tareas con los modelos reales. No bloquea la construcción. Ejecutadas el 25-12-2026 por un agente, con permiso del autor.

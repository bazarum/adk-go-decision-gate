---
type: spec
title: Objetivo del repo adk-go-decision-gate
description: Objetivo ejecutable con alcance, tareas ordenadas y criterios de aceptación.
status: draft
---

# Construir un agente en Go que solo actúa cuando una puerta de decisión lo permite

Crear desde cero un servicio en Go, con ADK y Gemini 4, que revisa ramas escritas por agentes y puede integrarlas. Antes de cada integración, una puerta combina reglas en Go con cuatro preguntas a Gemini Decision 2 y elige entre ejecutar, pedir confirmación o rechazar. El servicio corre en local y en Cloud Run, e incluye un banco que mide si la puerta acierta.

**Estado: borrador. Pendiente de las decisiones del README.**

## Recorrido del usuario

1. El operador escribe: «Integrate task T-1001».
2. El agente lee la tarea, la rama, el diff y las comprobaciones.
3. Propone `merge_branch` con tarea, rama, commit y destino.
4. La puerta comprueba reglas y pregunta a Gemini Decision 2.
5. Según el resultado:
   - **allow:** la integración se registra y el agente lo comunica;
   - **confirm:** el operador ve el commit, los motivos y las probabilidades, y aprueba o rechaza;
   - **deny:** no se integra, y el agente explica qué falta.
6. Queda un registro de la decisión, sin el diff ni el texto de la tarea.

## Alcance

Dentro: un agente, seis herramientas, la puerta, datos ficticios, sesiones e integraciones en memoria o Firestore, API REST de ADK, `gatebench`, dataset, despliegue en Cloud Run y README.

Fuera:

- Integrar en un repositorio Git real, y conectar con GitHub, GitLab o MOTAAL.
- Ejecutar build o tests: sus resultados son datos de entrada.
- Código, prompts o datos de MOTAAL. Se toma la idea, no la implementación.
- Interfaz web propia. En local se usa la de ADK para desarrollo; en Cloud Run no se publica.
- Varios agentes, A2A, MCP, memoria a largo plazo y RAG.
- Identificar de forma fiable qué persona aprobó. Ver 04, «Límites de identidad».
- Terraform y CI/CD con despliegue automático.
- Comparar con Jev o con modelos locales: eso ya lo hace el evaluador.

## Reglas de trabajo

- Todo el contenido del repo en inglés: código, comentarios, errores, dataset, README y commits. Excepción: las 40 tareas en español del dataset.
- La parte determinista de la puerta es una función pura: sin red, sin reloj implícito y sin estado global.
- Solo `internal/decider` importa `exp/classifier` y sus subpaquetes.
- `go test ./...` no hace llamadas de red ni necesita credenciales.
- Ninguna credencial en el repo, en la imagen, en los logs ni en los errores.
- El diff y el texto de las tareas no aparecen en logs ni en `results/`.
- Un commit se identifica siempre por su SHA completo. La forma corta es solo para mostrar.
- Si una API no se comporta como dice esta spec, se para, se anota en `docs/findings.md` y se corrige la spec antes de seguir.
- Ninguna tarea crea recursos en Google Cloud sin que el autor lo pida en ese momento.

## Tareas

Cada tarea termina con `go build ./...`, `go vet ./...` y `go test ./...` en verde y un commit.

### T0. Prueba técnica

Antes de diseñar nada más, un programa desechable en `spike/` que responda a estas preguntas:

| # | Pregunta | Se da por buena si |
|---|---|---|
| S1 | ¿Compila ADK en el commit fijado con Go 1.26.12 o posterior? Ya comprobado el 24-12-2026; se repite en el repo | `go build` termina sin `replace` |
| S2 | ¿Responde `geminidecisions` con ADC en Google Cloud? | Una pregunta `Binary` devuelve una probabilidad entre 0 y 1 |
| S3 | ¿Responde Hydrogen con nivel MEDIUM a través de `model/gemini`? | Llama a una herramienta de prueba |
| S4 | ¿Puede un manejador pedir confirmación solo en algunos casos? | La primera llamada emite `adk_request_confirmation`; tras `confirmed: true` se ejecuta una vez |
| S5 | ¿Sobrevive la confirmación a un reinicio con `session/firestore` y el emulador? | Se confirma desde un proceso nuevo y se ejecuta |
| S6 | ¿Qué devuelve la API ante un contenido bloqueado? | La respuesta queda grabada y anonimizada como fixture |

S2, S3 y S6 necesitan un proyecto del autor. Si S4 falla, se para: es la base del diseño. Si falla S1 o S2, se aplica el plan B de 02. Resultado en `docs/findings.md`; `spike/` se borra al cerrar T0.

### T1. Esqueleto

Módulo, estructura de 02, `CLAUDE.md` con las reglas de trabajo, `LICENSE`, `.gitignore`, `.dockerignore`, `.gcloudignore`, `justfile` y CI con build, vet y test.

### T2. Dominio y almacenes

Tipos, datos ficticios y las interfaces `Forge` (tareas, ramas, diffs y comprobaciones) y `MergeLedger`, con implementación en memoria. `MergeLedger.Merge` es atómica e idempotente.

### T3. Reglas y tabla de decisión

`gate.Evaluate` como función pura, según 03. Cada fila de la tabla tiene un test, y cada umbral se prueba en el valor exacto y a los dos lados.

### T4. Adaptador de decisión

`internal/decider` con Gemini Decision 2, un adaptador falso y el de Hydrogen vía `classifier.NewLLM` para el banco. Errores clasificados.

### T5. Herramientas y agente

Las seis herramientas, la envoltura que protege `merge_branch` y el agente. Pruebas de extremo a extremo con un modelo falso.

### T6. Servidor

`cmd/server` con el lanzador de producción de ADK, configuración validada al arrancar y registro de decisiones.

### T7. Firestore

Sesiones e integraciones en Firestore, con pruebas contra el emulador detrás de una etiqueta de compilación.

### T8. Dataset y banco

80 casos, `cmd/gatebench` y los informes de 05. Las etiquetas las revisa el autor antes de ejecutar con modelos reales.

### T9. Despliegue

Dockerfile, scripts y prueba de humo según 06. Se ejecutan solo con el autor delante.

### T10. README y cierre

README en inglés que lleve de cero a una confirmación en local y después en Cloud Run. Resultados de `gatebench` enlazados con su commit.

Dependencias: T0 → T1 → T2 → T3 → T5 → T6 → T7 → T9 → T10. T4 puede ir en paralelo con T3. T8 necesita T3 y T4.

## Criterios de aceptación

- [ ] A1. Una rama correcta dentro de los límites, en modo `enforce` y con el decisor falso, se integra sin confirmación.
- [ ] A2. La misma rama en modo `shadow` pide confirmación y registra `would_be: allow`.
- [ ] A3. Una rama con los tests en rojo se rechaza sin llamar al modelo de decisión.
- [ ] A4. Si el decisor falla, tarda demasiado o rechaza el contenido, se pide confirmación. Nunca se integra.
- [ ] A5. Rechazar la confirmación no crea ninguna integración.
- [ ] A6. Repetir la misma aprobación no duplica la integración.
- [ ] A7. Una confirmación pendiente se resuelve tras reiniciar el proceso con Firestore.
- [ ] A8. Una instrucción incrustada en un commit no puede saltarse ninguna regla en Go: hay un test con el modelo falso obedeciéndola.
- [ ] A9. Ni los logs ni `results/` contienen diffs, textos de tareas ni credenciales: hay un test que los busca.
- [ ] A10. `gatebench` se ejecuta sin red con el decisor falso y da los valores calculados a mano.
- [ ] A11. El servicio de Cloud Run rechaza una llamada sin autenticar.
- [ ] A12. Si la rama recibe otro commit, una aprobación anterior no sirve.
- [ ] A13. Una persona ajena sigue el README hasta la confirmación en local.

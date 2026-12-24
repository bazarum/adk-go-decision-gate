---
type: spec
title: Specs del repo adk-go-decision-gate
description: Índice, decisiones y riesgos de las specs para construir el agente en Go con puerta de decisión.
status: draft
---

# Specs: `adk-go-decision-gate`

Especificación para construir este repositorio con un agente de código (MOTAAL u otro). Todavía no hay código implementado.

## Orden de lectura

| Fichero | Contenido |
|---|---|
| [01-objetivo.md](01-objetivo.md) | Objetivo listo para lanzar: alcance, tareas en orden y criterios de aceptación |
| [02-arquitectura.md](02-arquitectura.md) | Componentes, paquetes, configuración, almacenamiento y dependencias |
| [03-puerta-de-decision.md](03-puerta-de-decision.md) | Reglas, preguntas, umbrales y confirmación humana |
| [04-agente-y-herramientas.md](04-agente-y-herramientas.md) | Agente, herramientas, datos ficticios y contrato REST |
| [05-evaluacion.md](05-evaluacion.md) | Dataset, `gatebench`, métricas y pruebas |
| [06-despliegue.md](06-despliegue.md) | Google Cloud, Cloud Run, permisos y comprobación |

Si dos ficheros se contradicen, manda el de número más alto, salvo en alcance, donde manda el 01.

## El sistema en una frase

Un operador pide a un agente que integre una rama escrita por otro agente; solo se integra sin preguntar si pasa una puerta hecha de reglas en Go y cuatro preguntas a Gemini Decision 2.

## De dónde sale el caso

De MOTAAL, mi harness de agentes. Hoy cada objetivo se lanza en uno de dos modos:

| Modo de MOTAAL | Qué hace al integrar |
|---|---|
| `manual` | Una persona aprueba la integración |
| `semiautomatico`, por defecto | Si hay consenso y todo va bien, llega al final sin pedir aprobación |

La puerta es un tercer modo: preguntar solo cuando hay duda. Este repo lo prueba aparte, con un repositorio simulado. Llevarlo a MOTAAL sería un objetivo posterior, con los datos de `gatebench` en la mano.

Otros casos de MOTAAL que descarté:

| Caso | Por qué no |
|---|---|
| Relanzar una tarea fallida | La consecuencia es gastar tokens; se explica peor y MOTAAL ya lo limita con un saldo de turnos |
| Cerrar un issue tras el arreglo | Se deshace con un clic: hay poco que proteger |
| Aprobar una tarea en el concilio | Ya decide un grupo de agentes por votación; exige explicar el concilio entero |

## Decisiones propuestas

| # | Decisión | Motivo |
|---|---|---|
| D1 | Repo `github.com/bazarum/adk-go-decision-gate`, licencia Apache 2.0 | ADK usa la misma licencia |
| D2 | Caso de uso: integrar ramas escritas por agentes, tomado de MOTAAL | Es un problema real, y MOTAAL ya tiene los dos extremos |
| D3 | Repositorio simulado, sin Git real ni código de MOTAAL | Se puede probar sin dar a un agente permiso de escritura sobre código |
| D4 | Gemini 4 Hydrogen (`gemini-4-hydrogen`), nivel MEDIUM, configurable | Es el modelo de Gemini 4 orientado a velocidad y tareas de agente |
| D5 | Gemini Decision 2 en Google Cloud con ADC | Sin claves de API: la identidad es la cuenta de servicio |
| D6 | ADK fijado a un commit de `main` hasta que haya versión con `geminidecisions` | No está en la v2.11.0. La alternativa es escribir un adaptador propio |
| D7 | Arranca en modo `shadow` | Toda integración pide confirmación hasta tener datos para automatizar |
| D8 | Firestore en Cloud Run, memoria en local | Una confirmación pendiente no puede perderse al cambiar de instancia |
| D9 | Contenido del repo en inglés; estas specs, en español | Son el documento de trabajo del autor |

## Hechos verificados el 24-12-2026

| Hecho | Fuente |
|---|---|
| Última versión de ADK para Go: v2.11.0 (18-12-2026), requiere Go 1.26.12 | proxy.golang.org y `go.mod` |
| `exp/classifier`, con `Classifier`, `Choice`, `Binary`, `Score` y `NewLLM`, está en v2.11.0 | Código de v2.11.0 |
| `exp/classifier/geminidecisions` está en `main` (`ffbca52a4e`, `b63f707ffe`, 20-12-2026) y no en v2.11.0 | API de GitHub; 404 en la etiqueta v2.11.0 |
| Ese paquete usa `global` por defecto en Vertex AI y **no lee** `GOOGLE_CLOUD_LOCATION` | Su `doc.go` |
| Si hay una clave de API en el entorno y no se indica backend, gana la clave | Su `doc.go` |
| El servidor web de ADK escucha en `127.0.0.1` y corta la escritura a los 15 s por defecto | `cmd/launcher/web/web.go`, v2.11.0 |
| Sin servicio de sesión configurado, ADK usa memoria y avisa en el log | Mismo fichero |
| `session/firestore` está en v2.11.0 | Código de v2.11.0 |
| Decisions API: Preview; permiso `aiplatform.endpoints.predict`, incluido en `roles/aiplatform.user` | [Google Cloud](https://docs.cloud.google.com/gemini/platform/models/capabilities/decisions) |
| Los paquetes de clasificador, lanzador, Firestore y herramientas compilan juntos con Go 1.26.12 en `v2.11.1-0.20261220223710-b63f707ffe3c` | Compilación de prueba fuera del repo |

Solo se ha comprobado que compilan: no se ha llamado a ningún modelo ni desplegado nada. La tarea T0 prueba el comportamiento antes de construir encima.

## Riesgos

| Riesgo | Qué se hace |
|---|---|
| Cambia la API experimental de ADK | Solo `internal/decider` la importa; versión fijada en `go.mod` |
| Cambia o se retira la Preview de Decision 2 | La puerta pasa a confirmación humana y el servicio sigue |
| El dataset es sintético y pequeño | Se publican recuentos y cota, y no se extrapola |
| Un texto en la rama consigue engañar a los dos modelos | Reglas en Go, rutas protegidas, límite de tamaño y registro de cada decisión |
| El código que se revisa sale hacia Google Cloud | Datos inventados en la demo y aviso en el README |
| Coste de una instancia olvidada | Mínimo 0 instancias y script de borrado |

## Decisiones abiertas

1. ¿ADK fijado a `main`, o adaptador propio sobre la v2.11.0 (D6)? La propuesta es `main`: menos código.
2. Proyecto y región de Google Cloud. La spec usa variables.

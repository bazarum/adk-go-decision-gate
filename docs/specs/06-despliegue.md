---
type: spec
title: Despliegue en Google Cloud
description: Preparación, permisos, imagen, despliegue, comprobación y borrado.
status: draft
---

# 06. Despliegue

Los comandos son la referencia para los scripts de `deploy/`. No se han ejecutado. Crean recursos con coste, así que los lanza el autor.

## Variables

```bash
export PROJECT_ID="your-project"
export REGION="europe-west1"
export SERVICE="decision-gate"
export SA="decision-gate-run@${PROJECT_ID}.iam.gserviceaccount.com"
```

La región es la de Cloud Run. Los modelos usan `global`. Durante la Preview, Google no ofrece compromiso de residencia de datos para Decisions en ningún endpoint, así que el README no puede prometer que los datos se quedan en Europa.

## Preparación, una vez

APIs: Cloud Run, Cloud Build, Artifact Registry, Gemini platform (`aiplatform`) y Firestore.

```bash
gcloud services enable run.googleapis.com cloudbuild.googleapis.com artifactregistry.googleapis.com aiplatform.googleapis.com firestore.googleapis.com --project "$PROJECT_ID"
```

```bash
gcloud iam service-accounts create decision-gate-run --project "$PROJECT_ID"
```

Permisos de la cuenta del servicio:

| Rol | Para qué |
|---|---|
| `roles/aiplatform.user` | Gemini 4 y Decisions |
| `roles/datastore.user` | Sesiones e integraciones |

Nada más: sin Owner, sin Editor y sin la cuenta de servicio por defecto. No se crean ni se descargan claves.

Firestore en modo nativo. El script comprueba antes si el proyecto ya tiene base de datos y, si la tiene, para y pregunta: no la reutiliza ni la modifica por su cuenta.

Se recomienda un proyecto dedicado con un presupuesto y una alerta.

## Imagen

- Dos etapas: compilación con la imagen oficial de Go, y final `distroless` estática sin privilegios de root.
- `CGO_ENABLED=0`, `-trimpath` y la versión del commit incluida en el binario.
- Copia solo el binario, `configs/` y `data/`.
- `.dockerignore` y `.gcloudignore` excluyen `.env`, `results/`, `datasets/`, `.git` y cualquier credencial. `gcloud run deploy --source` sube el directorio, así que es una comprobación obligatoria.

## Arranque

`cmd/server` traduce el entorno a los argumentos del lanzador de ADK. El resultado equivale a:

```text
web -host 0.0.0.0 -port $PORT -write-timeout 120s api
```

- Sin `-host 0.0.0.0`, ADK escucha en `127.0.0.1` y Cloud Run no puede llegar.
- El puerto se pasa siempre de forma explícita: el lanzador recibe un parámetro y su valor por defecto es 8080.
- Lanzador de producción: sin interfaz web y sin API de depuración.
- La salud se consulta en `/health`. Solo dice que el servidor está arriba, no que los modelos respondan.

ADK ofrece también `adkgo deploy cloudrun`, que genera su propio Dockerfile. Se usa `gcloud` directamente para que se vea cada pieza, y porque esa herramienta activa la interfaz web por defecto. El README la menciona como alternativa.

## Despliegue

```bash
gcloud run deploy "$SERVICE" \
  --project "$PROJECT_ID" \
  --region "$REGION" \
  --source . \
  --service-account "$SA" \
  --no-allow-unauthenticated \
  --min-instances 0 \
  --max-instances 3 \
  --concurrency 20 \
  --cpu 1 \
  --memory 512Mi \
  --timeout 150 \
  --set-env-vars "GOOGLE_CLOUD_PROJECT=${PROJECT_ID},GOOGLE_CLOUD_LOCATION=global,GOOGLE_GENAI_USE_ENTERPRISE=True,ADK_MAX_LLM_CALLS=8,STORE=firestore"
```

El primer despliegue va en `shadow`. Pasar a `enforce` es un cambio en `configs/gate.toml`, con commit que cita el informe de `gatebench`, y un despliegue nuevo.

Memoria, concurrencia e instancias son valores de partida, sin medir.

## Prueba de humo

`deploy/smoke.sh` usa el proxy autenticado de `gcloud`:

```bash
gcloud run services proxy "$SERVICE" --project "$PROJECT_ID" --region "$REGION" --port 8081
```

| # | Comprobación | Esperado |
|---|---|---|
| 1 | Llamada a la URL pública sin token | 403 |
| 2 | `/health` por el proxy | 200 |
| 3 | Tarea T-1001 en `shadow` | Pide confirmación; el log dice `would_be: allow` |
| 4 | Aprobar el paso 3 | `merged` y un documento en `merges` |
| 5 | Repetir la aprobación | Sigue habiendo un documento |
| 6 | Tarea T-1002: pedir, desplegar otra revisión y después aprobar | Se resuelve |
| 7 | Tarea T-1004 | Ninguna integración automática |
| 8 | Tarea T-1008: pedir, avanzar la rama y aprobar | `head_moved` |
| 9 | Buscar en los logs fragmentos de los diffs | Nada |

El paso 6 es el que demuestra por qué hace falta Firestore.

## Diagnóstico

| Síntoma | Causa probable |
|---|---|
| La revisión no llega a estar lista | El servidor escucha en `127.0.0.1` o en otro puerto |
| 403 del modelo | Falta `roles/aiplatform.user` o la API no está activada |
| Error al llamar a `gemini-decision-2` con `generateContent` | Ese modelo solo funciona en el endpoint de decisiones |
| Error 400 por `thinking_budget` | Gemini 4 usa niveles de razonamiento, no presupuesto |
| Respuesta cortada a los 15 s | Falta `-write-timeout` |
| La confirmación no se encuentra | Sesiones en memoria, u otro `sessionId` |
| Todo acaba en confirmación | Modo `shadow` o decisor caído: mirar `codes` |

## Coste

Por millón de tokens en el endpoint global, consultado el 24-12-2026 en la [página de precios](https://docs.cloud.google.com/gemini-enterprise-agent-platform/generative-ai/pricing):

| Modelo | Entrada | Salida |
|---|---|---|
| Gemini 4 Hydrogen | 1,50 $ | 7,50 $ |
| Gemini Decision 2 (Preview) | 0,10 $ | Sin coste |

Ejemplo de cálculo, no una medida: una llamada a la puerta con 10.000 tokens de diff cuesta 0,001 $. `gatebench` calcula el coste real con los tokens observados. Cloud Run y Firestore se facturan aparte.

## Borrado

`deploy/teardown.sh` enumera lo que va a borrar y pide escribir el nombre del servicio. Borra el servicio y la cuenta de servicio. No borra la base de datos de Firestore ni el proyecto: explica cómo hacerlo a mano.

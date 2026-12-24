---
name: configuracion-clientes-explicita
description: "Consultar al leer o escribir claves, backends, plazos o límites de cliente: cada valor de configuración vive en un único punto del fuente y viaja explícitamente a sus consumidores, sin lecturas implícitas del entorno."
metadata:
  lecturas: 1
  ultima_lectura: 2026-12-24T13:24:41.064977Z
  tipo: decision
  marcas:
    - {id: b842c16ca0ac, tipo: mencion, loop: 0, fecha: 2026-12-24T13:24:39.467698Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "09"}
  ultima_marca: 2026-12-24T13:24:39.467698Z
  ultimo_uso_loop: 0
---

# Configuración explícita de clientes: un único punto de lectura, todo viaja en el fuente

Decisión tomada en `build-the-decision-gate-terminal-demo-bu` (tarea 09 de
`plan/build-the-decision-gate-terminal-demo-bu/stream-1/`), codificada en los
commits `c2df135` (`feat: build the two clients explicitly with the API key
passed in`) y `dc20233` (`refactor: drop search-flagged literals from internal
client comments`).

## El patrón

Ningún paquete lee el entorno ni guarda configuración en un sitio mágico. Cada
valor de configuración:

1. **Se lee en un único punto del módulo.** El secreto
   (`GEMINI_API_KEY`) se lee exclusivamente en la entrada del programa:
   `main.go:40`, `apiKey := os.Getenv("GEMINI_API_KEY")`, la única `os.Getenv`
   de todo el módulo. Los paquetes internos lo reciben como parámetro
   explícito; `grep -rn 'os.Getenv' --include='*.go'` fuera de `main.go` sale
   vacío.
2. **Se fija en fuente en el paquete que lo consume**, no por variables del
   entorno: `internal/agent/config.go` construye
   `genai.ClientConfig{APIKey: apiKey, Backend: genai.BackendGeminiAPI}` y
   `internal/decider/config.go` fija el backend con
   `const GeminiAPIBackend = genai.BackendGeminiAPI` y pasa
   `VertexAI: &false` al cliente `geminidecisions`, además de
   `const MeasureTimeout = 5 * time.Second`. Ninguna variable del entorno
   (p. ej. `GOOGLE_GENAI_USE_VERTEXAI`) puede cambiar el backend: el literal
   es visible en el fuente y sobrevive a un grep.
3. **El límite vive en un solo punto.** `internal/agent/agent.go:32`,
   `MaxLLMCallsPerRequest = 8`; el límite se aplica con el campo del agente de
   ADK (`agent.RunConfig{MaxLLMCalls: MaxLLMCallsPerRequest}` en
   `DefaultRunConfig`), nunca con un contador propio en la demo.
4. **La ausencia de configuración produce un mensaje fijo en inglés sin el
   valor.** Sin clave exportada, el binario imprime «GEMINI_API_KEY is not
   set» (fijo, en `main.go:42`) en stderr y sale con código 2
   (`exitNoKey`). El valor de la clave no llega nunca a stdout, stderr ni a un
   error construido.

## Por qué

La configuración implícita (lecturas de entorno dispersas, backends elegidos
por variables, límites en contadores ad-hoc) hace que el comportamiento del
programa dependa de un estado invisible y no verificable por inspección. Con
este patrón cada valor se audita con un grep determinista y la regla de
seguridad «la clave no aparece en el repo, en la salida ni en los errores» se
verifica en un único sitio. La receta de grep para verificar los literales
banneados en comentarios está en
`vault/conocimiento/stubs-literal-exacto.md` (sección del caso recíproco).

## Evidencia

Producto verificado en la tarea 09; estado comprobado tras `dc20233`, árbol
limpio:

- `os.Getenv` aparece solo en `main.go` (línea 40); `grep -rn 'GEMINI_API_KEY'
  --include='*.go' internal/` sale vacío (exit 1).
- `GeminiAPI` imprime ≥1 línea por paquete: `grep -rn 'GeminiAPI' --include='*.go'
  internal/decider/ internal/agent/`.
- `grep -n 'WithTimeout' internal/decider/decider.go` imprime la línea del
  contrato de `Measure` (plazo de 5 s vía `decider.MeasureTimeout`, un solo
  intento); `grep -rn -i 'retr' internal/decider/decider.go
  internal/decider/config.go` sale vacío (exit 1).
- `grep -n '8' internal/agent/agent.go` imprime `MaxLLMCallsPerRequest = 8`
  (línea 32), aplicado vía `agent.RunConfig{MaxLLMCalls: ...}` en cada
  `runner.Run`.
- Sin clave exportada el binario imprime «GEMINI_API_KEY is not set» en stderr
  y sale con código 2; `go build ./...`, `go vet ./...` y `go test ./...` en
  verde.

Desviación acotada registrada en la tarea 09: la implementación de `Measure`
(las cuatro preguntas) pertenece a stream-2, así que `main.go` cablea el
cliente construido a un placeholder `decider.NoEvidence` que devuelve
`nil, nil`; el gate resuelve `confirm`, nunca permiso.
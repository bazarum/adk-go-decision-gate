---
name: cierre-modulo-go-sin-red
description: Consultar al inicializar o revalidar el módulo Go sin red; describe el cierre y sus comprobaciones reproducibles, que se ejecutan a mano (el script de automatización se eliminó del repo).
metadata:
  tipo: workflow
  marcas:
    - {id: 2b9b53e2132c, tipo: mencion, loop: 0, fecha: 2026-12-24T13:04:56.146323Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "03"}
    - {id: 506c9975fae2, tipo: mencion, loop: 0, fecha: 2026-12-24T13:14:16.006563Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "04"}
    - {id: 51235d1302ca, tipo: mencion, loop: 0, fecha: 2026-12-24T12:58:59.51067Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "02"}
  ultima_marca: 2026-12-24T13:14:16.006563Z
  ultimo_uso_loop: 0
---

# Cierre del módulo Go sin red: procedimiento verificado

Producto: commit `51d3d54` (`feat: initialize Go module with ADK and genai
pinned per spec`) con `go.mod`, `go.sum` y `main.go` (único fichero `.go` del
módulo). Origen: tarea 02 de
`build-the-decision-gate-terminal-demo-bu`
(`plan/build-the-decision-gate-terminal-demo-bu/stream-1/02.md`), cuyo `[juez]`
verificó cada comprobación abajo reproducida. Ninguna consulta de similitud del
inventario devolvió entrada equivalente activa ni archivada: el índice solo
tenía `contrato-exp-classifier` (mapa de tipos de `exp/classifier`) y los
índices de área, que no cubren el procedimiento.

## Cierre y verificación del módulo sin red

Precondición: toolchain local que cumple el mínimo de la spec (comprobar con
`GOTOOLCHAIN=local go version`; nunca forzar descarga de toolchain ni bajar la
directiva si queda por debajo).

Cierre: `go mod init github.com/bazarum/adk-go-decision-gate`, directiva `go` al
mínimo exacto de la fila `| Go |` de `docs/specs/02-arquitectura.md` (el literal
de la spec, no una versión descubierta en la máquina), requires explícitos de
`google.golang.org/adk/v2` (el pin de la spec) y `google.golang.org/genai`
(la que exige el `go.mod` de ADK) con `GOPROXY=off GOTOOLCHAIN=local` resueltos
íntegros desde el módulo cache (`go env GOMODCACHE`), `main.go` mínimo con
imports blank de esos dos módulos para que el tidy no los descarte, y cierre con
`GOPROXY=off GOTOOLCHAIN=local go mod tidy`.

Verificación: ejecutar a mano desde la raíz del repo las comprobaciones
reproducibles del juez de esta nota (el script `scripts/cierre-modulo-go-sin-red.sh`
que las automatizaba se eliminó del repo en la tarea 04 del plan `finish-demo`:
no forma parte de la demo). Sin red ni descarga de toolchain: todo `go` debe
ir con `GOPROXY=off GOTOOLCHAIN=local`. Las comprobaciones: directiva `go` al mínimo
exacto de la spec comparada como versión completa con `sort -V` (sin literales
fijados: los lee de `docs/specs/02-arquitectura.md`), sin `replace` ni
`toolchain`, `grep -c '// indirect' go.sum` = 0, primer bloque `require`
exactamente `google.golang.org/adk/v2` y `google.golang.org/genai`,
`go list -m` de ambas (ADK contra el pin de la spec, genai contra `go.mod`),
`go mod tidy` sin diff y `go build`/`vet`/`test ./...` en verde. Se usa al
inicializar el módulo y al revalidar el cierre (tareas que tocan
`go.mod`/`go.sum` o añaden imports de ADK).

Dos matices de la verificación (criterios que el script eliminado aplicaba y
que conviene conocer al comprobar a mano):

- El patrón parcial `^go 1.26` está **vetado**: acepta `1.26.5`, menor que el
  mínimo (bloqueo real ocurrido en la iteración de validación de la tarea 02,
  toolchain `go1.26.5` antes del desbloqueo). Por eso hay que comparar la
  versión completa extraída de la fila Go de la spec, no el patrón parcial.
- El check «tidy sin diff» (`git diff --exit-code go.mod go.sum`) solo pasa con
  árbol limpio posterior a commitear lo que el tidy escriba; ante deriva hay
  que restaurar `go.mod`/`go.sum` con `git checkout --` para poder reejecutar
  la comprobación. El check `grep -c '// indirect' go.sum` mira `go.sum`, no
  `go.mod`: sigue siendo válido con requires indirectos presentes en `go.mod`.

Comprobaciones puntuales fuera del script (criterios por-commit de los jueces,
no invariantes del módulo): `grep -q '^module github.com/bazarum/adk-go-decision-gate$'
go.mod` y los imports blank de `main.go` (`grep -q 'google.golang.org/adk/v2/agent'
main.go`, `grep -q 'google.golang.org/genai' main.go`).
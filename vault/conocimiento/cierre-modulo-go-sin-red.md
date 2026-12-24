---
name: cierre-modulo-go-sin-red
description: Consultar al inicializar o revalidar el módulo Go sin red; procedimiento verificado de cierre (directiva `go` al mínimo de la spec, dependencias pinadas desde el módulo cache) con sus comprobaciones reproducibles.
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

## Procedimiento

Precondición: toolchain local que cumple el mínimo de la spec (comprobar con
`GOTOOLCHAIN=local go version`; nunca forzar descarga de toolchain ni bajar la
directiva si queda por debajo).

1. `go mod init github.com/bazarum/adk-go-decision-gate` y
   `go mod edit -go=<mínimo-de-la-spec>`.
2. Requires explícitos con `GOPROXY=off GOTOOLCHAIN=local`, resueltos íntegros
   desde el módulo cache local (`go env GOMODCACHE`):
   - `google.golang.org/adk/v2@v2.11.1-0.20261220223710-b63f707ffe3c` (el pin
     de `docs/specs/02-arquitectura.md`, no una versión descubierta en la
     máquina);
   - `google.golang.org/genai@v1.82.0` (la que exige el `go.mod` de ADK).
3. `main.go` mínimo (package `main`) con importaciones blank de
   `google.golang.org/adk/v2/agent` y `google.golang.org/genai`, para que el
   tidy no las descarte.
4. Cerrar con `GOPROXY=off GOTOOLCHAIN=local go mod tidy`.
5. Verificar con las comprobaciones del juez (abajo) y commit.

## Comprobaciones reproducibles del juez

- Módulo y directiva `go` al mínimo exacto, en ambas direcciones, comparada
  como versión completa contra el literal de la fila Go de
  `docs/specs/02-arquitectura.md` (`| Go | 1.26.12 o posterior |`):
  `awk '/^go /{print $2; exit}' go.mod` y el literal de la spec (en el commit
  `51d3d54`: `1.26.12`), unidos con `sort -V -u`: debe quedar un único valor
  (igualdad). El patrón parcial `^go 1.26` queda **vetado**: acepta `1.26.5`,
  menor que el mínimo (bloqueo real ocurrido en la iteración de validación de
  la tarea 02, toolchain `go1.26.5` antes del desbloqueo).
- `grep -q '^module github.com/bazarum/adk-go-decision-gate$' go.mod` → 0.
- `grep -q '^replace' go.mod` → distinto de 0 (ausente);
  `grep -q '^toolchain' go.mod` → distinto de 0 (ausente).
- `grep -c '// indirect' go.sum` → 0.
- Primer bloque `require` de `go.mod` (el único sin `// indirect`) lista
  exactamente `google.golang.org/adk/v2` y `google.golang.org/genai`.
- `GOPROXY=off GOTOOLCHAIN=local go list -m google.golang.org/adk/v2` imprime
  `google.golang.org/adk/v2 v2.11.1-0.20261220223710-b63f707ffe3c`;
  `go list -m google.golang.org/genai` → `v1.82.0`.
- `grep -q 'google.golang.org/adk/v2/agent' main.go` y
  `grep -q 'google.golang.org/genai' main.go` → 0.
- `GOPROXY=off GOTOOLCHAIN=local go mod tidy` no cambia nada:
  `git diff --exit-code go.mod go.sum` → 0.
- `find . -name '*.go' -not -path './plan/*' -not -path './.ralph/*' -not -path './vault/*' -not -path './.git/*'`
  lista solo `./main.go`.
- `GOPROXY=off GOTOOLCHAIN=local go build ./...`, `go vet ./...` y
  `go test ./...` en verde sin red (con el módulo cerrado en `51d3d54`;
  `go test` sin suite aún en ese commit).
## Addendum: estado post-esqueleto (commit `dd8fe43`)

Este cierre describe el estado de `51d3d54`, antes del esqueleto de paquetes.
Al importar `exp/classifier` por primera vez (`internal/decider/classifier_import.go`,
importación en blanco con `_`), `GOPROXY=off go mod tidy` registró 32 requires
`// indirect` en `go.mod` (entre ellos `github.com/google/safehtml v0.1.0` y
`golang.org/x/oauth2 v0.38.0`, según la evidencia de la línea 48 de
`plan/build-the-decision-gate-terminal-demo-bu/stream-1/03.md`) más líneas
`/go.mod` en `go.sum`; ningún fichero se editó a mano, los escribió la
herramienta. Consecuencias para las comprobaciones de arriba: el check
«tidy sin diff» (`git diff --exit-code go.mod go.sum`) solo pasa con árbol
limpio posterior a commitear el cambio que la herramienta escribió, pues el
tidy reescribe `go.mod`/`go.sum` si falta cualquier require indirecto; en
cambio, el check `grep -c '// indirect' go.sum` sigue siendo válido (mira
`go.sum`, que en `dd8fe43` imprime 0, no `go.mod`, que imprime 32). No hay
dependencias directas nuevas.
## Addendum: estado post-`internal/agent` (commit `9740616`, revalidado en `be8b4f8`)

Al importar por primera vez el submodule ADK `model/gemini` en
`internal/agent/agent.go` (creado en `9740616`), `GOPROXY=off go mod tidy`
registró un require indirecto más: `cloud.google.com/go/auth/oauth2adapt
v0.3.1`, que quedó entre las 32 requires `// indirect` del addendum anterior
(según las líneas de evidence de la hoja de `agent.go` y la hoja de cierre en
`plan/build-the-decision-gate-terminal-demo-bu/stream-1/04.md`). El
addendum de `dd8fe43` sigue siendo cierto: no sumó contadores, solo un
indirect preexistente; require directo nuevo cero (el primer bloque `require`
lista exactamente `google.golang.org/adk/v2` y `google.golang.org/genai`).
Ningún fichero se editó a mano. Nota de recuento en el árbol actual: las
requires `// indirect` de `go.mod` ya son 33 tras `9740616`, así que el literal
«32» de arriba describe `dd8fe43`, no el HEAD. El cierre del paquete (`be8b4f8`)
revalidó `grep -c '// indirect' go.sum` = 0, sin `replace` ni `toolchain`, y
`build`/`vet`/`test ./...` en verde sin red ni credenciales. Regla operativa:
al contrastar el estado de `go.mod` contra esta nota, comparar requires
indirectas por nombre (el set, no solo el contador), porque cada submodule
nuevo de ADK puede añadir un indirect del grafo sin tocar las directas.

## Matiz: acotar el grep al subárbol correcto

Un criterio de verificación global («el único fichero del repo que importa
X») puede ser legítimamente violado por otra tarea del mismo lote. Cuando
ocurra, la verificación no se relaja: se acota al subárbol donde el criterio
vale y se declara la exclusión explícitamente.

Caso real (tarea 04 de
`build-the-decision-gate-terminal-demo-bu`, objeción de la revisión 2 en la
sección «Objeciones de arquitectura» de
`plan/build-the-decision-gate-terminal-demo-bu/stream-1/04.md`): el criterio
«`internal/agent/agent.go` es el único fichero que importa
`google.golang.org/genai` de forma directa» era falso a alcance repo desde
antes de empezar: `main.go` importa `genai` porque la tarea publicada 02 de
arquitectura lo exige (import en blanco para que el tidy no lo descarte).
Los criterios se corrigieron a «único fichero bajo `internal/`» y se
conservaron en la revisión 5. Verificable en `be8b4f8`:
`grep -rln 'google.golang.org/genai' --include='*.go' internal/` imprime solo
`internal/agent/agent.go`, mientras el alcance repo listaría también
`main.go`.

Es el tercer caso del mismo criterio reincidente de exactitud + alcance, tras
el patrón parcial `^go 1.26` ya enlazado arriba (la nota
`stubs-literal-exacto.md`, commit `5809bb1`, que no se toca): literal
exacto `panic("not implemented")`, patrón parcial `^go 1.26` y ahora
alcance de grep. Regla operativa: al definir un grep de verificación, fijar
primero el subárbol (`internal/`, no `.`), y si otra tarea del lote viola el
criterio fuera de él, declarar la exclusión en el criterio en vez de cambiar
el criterio o relajarlo.

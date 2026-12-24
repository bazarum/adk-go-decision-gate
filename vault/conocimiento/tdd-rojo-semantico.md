---
name: tdd-rojo-semantico
description: "Consultar al planificar tareas test TDD sobre código Go aún sin implementar (stub panic): pruebas que nacen en rojo semántico, verificación del rojo con go test -run dirigido y evidencia del trazo del pánico."
metadata:
  # tipo permitido: spec|decision|metodologia|pitfall|referencia|workflow|interfaz|pantalla|evidencia|historia
  tipo: workflow
---

# Prueba TDD en rojo semántico: stubs compilables, rojo verificado y evidencia trazada

Patrón adoptado en `build-the-decision-gate-terminal-demo-bu` para sus tareas
test (04, 06 y 07 de `plan/build-the-decision-gate-terminal-demo-bu/stream-1/`):
las tareas test nacen en rojo por diseño, pero un rojo *semántico*, no uno de
compilación. Sirve cuando una tarea test llega antes que la implementación y
ambas comparten tipos y firmas fijados por una tarea de construcción previa.

## El patrón

1. **Tipos y firmas fijados con stubs compilables.** La tarea de construcción
   deja los tipos, las constantes y las firmas exactas, con cuerpos que
   paniquean el literal único `panic("not implemented")`. Las pruebas
   compilables sobre esos stubs obligan a escribir la prueba contra el contrato
   real (`go build ./...` y `go vet ./...` en verde) y fallan solo en runtime,
   con el pánico trazado en la llamada exacta al stub (p. ej. `gate.Evaluate`).
2. **Rojo verificado con `go test -run` dirigido.** Ejecutar
   `go test -run 'TestUno|TestDos' ./paquete/` nombrando los `Test...` exactos
   y comprobar que el código de salida es distinto de 0, que la salida nombra
   cada prueba como fallida y que muestra `panic: not implemented` trazado en
   la llamada al stub. Nunca aceptar un `-run` que dé `[no tests to run]` con
   exit 0: eso es rojo falso (el patrón no casó con ningún test), no rojo
   semántico. El literal exacto del pánico sigue el criterio de
   `vault/conocimiento/stubs-literal-exacto.md`.
3. **Verificación cruzada verde.** `go build ./...` y `go vet ./...` deben
   terminar con código 0 *con las pruebas nuevas presentes*: así se prueba que
   el rojo es semántico (falla en runtime) y no de compilación.
4. **Constantes de negocio como literales en las pruebas.** Umbral, códigos y
   demás valores que fijan el comportamiento se escriben como literales en la
   prueba (0.30, 0.20, 0.80, 0.90; `possible_manipulation`, ...), no
   importados de la implementación, para que la prueba fije el contrato y no
   lo refleje.
5. **Casos de prioridad y de acumulación explícitos.** Cuando la tabla de
   decisión tiene orden (gana la primera fila que se cumple), incluir casos de
   conflicto que prueben la prioridad (p. ej. fila 3 `confirm` por delante de
   los `deny` de las filas 4 y 5) y casos que exijan acumular todos los motivos
   cumplidos, no solo el primero.
6. **Inyección por campos de función para probar el integrador antes de
   implementar.** Cuando un integrador llama a una dependencia aún sin
   implementar, la dependencia se modela como un campo de función de la struct
   (inyectable en la prueba con una implementación de doble); la prueba del
   integrador así se escribe y pasa antes de que exista la dependencia real, y
   la implementación posterior solo cambia el valor por defecto del campo.

## Por qué

Un rojo de compilación no prueba que la prueba ejercite el contrato: cualquier
error de tipos la enrojece y no distingue «implementación ausente» de «prueba
mal escrita». El `panic("not implemented")` da un rojo único, trazable hasta la
línea exacta del stub. El `-run` dirigido con exit ≠ 0 y nombres visibles
descarta el modo silencioso más fácil de colar en CI: `go test -run` que no
casa ningún test y termina con exit 0 mientras la implementación sigue ausente.

## Evidencia

Producto commiteado (no los ficheros de review, gitignored): commit `9720b93`
(`test: red decision-table tests for the gate (spec 03 nine rows)`), que añade
`internal/gate/decision_table_test.go`:

- `TestDecisionTableNineRows` y `TestConfirmAccumulatesReasons` nombrados
  literalmente en el título del test (el `-run` dirigido los nombra a ambos).
- Umbrales como literales: `0.30` probado en ambos lados (0.30 confirma;
  0.2999999999 no), `0.20` deniega vs 0.2000000001 no, `0.80` y `0.90` en sus
  frontera correspondientes.
- Fila de prioridad: caso con `Manipulation` ≥ 0.30 y `TaskCompleted` ≤ 0.20
  cuyo resultado es `confirm` con `possible_manipulation`, no `deny`.
- `TestConfirmAccumulatesReasons`: motivos de las filas 3, 6, 7 y 9 acumulan
  todos sus códigos en `Decision.Codes`.

`internal/gate/rules.go:13,19` contienen `panic("not implemented")` en
`CheckRules` y `Evaluate`; la salida del `-run` dirigido traza el pánico en la
llamada a `gate.Evaluate` con `go build ./...` y `go vet ./...` en verde.

Origen: objetivo `build-the-decision-gate-terminal-demo-bu`, tarea `07`
(`plan/build-the-decision-gate-terminal-demo-bu/stream-1/`); el patrón
estructural de rojo semántico sostiene también las tareas 04 y 06 del mismo
stream.
---
name: inyeccion-campos-funcion-stubs
description: Consultar al escribir tests o codigo productivo cuyos colaboradores son stubs en panic; decision de testing del repo de hacer testeable el codigo pasando esas dependencias como campos de funcion con valor por defecto real, sin tocar la rama de produccion.
metadata:
  # tipo permitido: spec|decision|metodologia|pitfall|referencia|workflow|interfaz|pantalla|evidencia|historia
  tipo: decision
  marcas:
    - {id: fc3bddb4db85, tipo: mencion, loop: 0, fecha: 2026-12-24T13:15:22.63386Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "08"}
  ultima_marca: 2026-12-24T13:15:22.63386Z
  ultimo_uso_loop: 0
---

# Inyección por campos de función con valor por defecto real para probar sobre stubs en panic

Decision de testing del repo (tarea 04 de `build-the-decision-gate-terminal-demo-bu`,
`plan/build-the-decision-gate-terminal-demo-bu/stream-1/04.md`): hacer testeable
código productivo cuyos colaboradores son stubs en pánico
(`panic("not implemented")`, el literal exacto fijado por la tarea de esqueleto 03,
ver `vault/conocimiento/stubs-literal-exacto.md`) pasando esas dependencias como
**campos de función** con **valor por defecto las implementaciones reales**.

## El patrón

1. El tipo productivo declara cada colaborador como campo de función, no como
   llamada directa al paquete colaborador. En `internal/agent`, `MergeTool`
   declara `CheckRules func(t *forge.Task) []string`,
   `Evaluate func(t *forge.Task, ev *gate.Evidence) gate.Decision` y las
   costuras del registro `Merged func(taskID string) bool` y
   `Record func(taskID string)`.
2. El constructor de producción rellena esos campos con las implementaciones
   reales: `NewMergeTool(ledger)` asigna `gate.CheckRules`, `gate.Evaluate`,
   `ledger.Merged` y `ledger.Record`. La rama de producción queda intacta; la
   inyección existe solo para pruebas, sin red ni estado global.
3. Los tests construyen el tipo directamente (composite literal) con dobles en
   esos campos y el happy path se baja a un test determinista, sin esperar a
   que los stubs dejen de panificar y sin ejecutar ningún stub.

## Por qué

El esqueleto de la tarea 03 deja `gate.CheckRules`, `gate.Evaluate` y el
registro de `forge` en `panic("not implemented")`. El happy path de la revisión
4 de la tarea 04 exigía `denied`/`merged` y una integración registrada contra
esos esqueletos, así que cualquier llamada real al manejador panificaba: los
tests TDD no podían ejercitar el flujo sin implementación. La corrección
aplicada en la revisión 5 fue inyectar las cuatro costuras como campos de
función: el orden exigido por la spec 03 (lectura del duplicado, reglas antes
que el decisor, evaluación pura antes de la escritura en el registro) se
verifica inspeccionando y testeando los campos inyectados, y los tests no
dependen del estado de las tareas de implementación futuras.

## Evidencia (producto commiteado)

- Commit `4f4e422` (`feat: add merge_branch tool in internal/agent with
  injected gate and ledger seams`, `internal/agent/tools_merge.go`, rama
  `motaal/build-the-decision-gate-terminal-demo-bu-01`): los cuatro campos de
  función con sus comentarios de valor por defecto y `NewMergeTool`, que los
  rellena con `gate.CheckRules`, `gate.Evaluate`, `ledger.Merged` y
  `ledger.Record`.
- Commit `f90f270` (`test: add merge_branch tests with injected gate and
  ledger doubles`, `internal/agent/tools_merge_test.go`, misma rama): dobles
  inyectados (`fakeLedger`, `fakeDecider`, `Evaluate` y `CheckRules` de
  closure) y pruebas deterministas: regla que falla devuelve `denied` sin
  llamada al decisor, `allow` produce `merged` con una sola escritura, la
  segunda llamada no duplica la integración. Ningún test ejecuta los stubs en
  pánico.
- Origen del criterio: revisiones de la tarea 04
  (`plan/build-the-decision-gate-terminal-demo-bu/stream-1/04.md`, línea 25 de
  restricciones y corrección de la revisión 4→5); destilado en la revisión de
  la tarea 08 (`08-review-plan.md`, hallazgo D1).

## Límites y relación con otras notas

- No sustituye la verificación de rojo TDD: los stubs siguen panificando y las
  pruebas de las propias reglas (tarea 08, `internal/gate/rules_test.go`) nacen
  en rojo trazando `panic("not implemented")`. La inyección aplica al código
  que *consume* a los stubs, no al que los *define*.
- El literal exacto del pánico y su verificación con grep negativo siguen en
  `vault/conocimiento/stubs-literal-exacto.md`; esta nota es ortogonal (cómo
  probar sobre ellos, no cómo verificarlos).
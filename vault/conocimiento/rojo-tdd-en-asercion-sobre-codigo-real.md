---
name: rojo-tdd-en-asercion-sobre-codigo-real
description: "Consultar al escribir pruebas TDD contra stubs con panic(\"not implemented\"): el rojo esperado debe llegar por aserciones que fallan ejecutando el código real (pánico recuperado y canalizado a la aserción), no por dobles que sustituyen la implementación y dan verde."
metadata:
  # tipo permitido: spec|decision|metodologia|pitfall|referencia|workflow|interfaz|pantalla|evidencia|historia
  tipo: decision
---

# Rojo TDD en aserción sobre código real, dobles solo en costuras

Decisión tomada durante `build-the-decision-gate-terminal-demo-bu` (tarea 06
de `plan/build-the-decision-gate-terminal-demo-bu/stream-1/`): cuando las
pruebas nuevas se escriben en rojo contra stubs panificantes
(`panic("not implemented")`), el rojo esperado debe llegar por una **aserción
que falla ejecutando el código real**, no por dobles inyectados que sustituyen
la implementación y terminan en verde. Es la tercera aplicación del mismo
criterio de debilitamiento de verificación
(`vault/conocimiento/stubs-literal-exacto.md`), y la primera en dirección
opuesta: allí se vetaba un literal falso que aceptaba variantes; aquí se vetó
un **falso verde** que evitaba el rojo. Fue el primer rechazo formal del juez
en el objetivo (intento 1 de la hoja de la suite): «la suite de pruebas no
queda en rojo esperado: termina en verde en lugar de fallar».

## El patrón

En TDD sobre código aún no implementado:

1. **El rojo nace de una aserción escrita, no de un doble.** Los casos que
   verifican el contrato pendiente ejecutan los stubs reales. El pánico del
   stub se recupera en la propia unidad bajo prueba (en esta demo,
   `merge_branch` lo convierte en `ErrInternal` con `defer/recover`) y se
   canaliza a la aserción ya escrita del resultado esperado, de modo que la
   prueba falla en rojo exactamente con ese mensaje
   (`status = "internal error", want "merged"`, etc.).
2. **Los dobles inyectados quedan solo para los casos de costura**: los que
   ejercen comportamiento del propio test harness o de las costuras de
   inyección (aprobación explícita registrada una sola vez, merge repetido
   sin duplicar, decisor con error o evidencia inválida → `confirm`, nunca
   permiso). Ningún caso verde ejecuta un stub panificante.
3. **El verde del doble no cuenta como rojo de TDD.** Si los dobles
   sustituyen `CheckRules`/`Evaluate`/registro y la suite entera pasa, la
   aserción del contrato pendiente nunca se ejercita: no hay rojo, solo una
   implementación falsa del futuro comportamiento.

## Por qué

El rojo de TDD es la prueba de que la aserción mira el código que falta. Un
doble que panifica da rojo por la vía equivocada (el doble mismo, no la
aserción); un doble que implementa el contrato da verde y borra la aserción.
Solo ejecutar el stub real a través de la aserción escrita garantiza que,
cuando la implementación llegue, la misma prueba pase sin tocar el test: el
rojo y el verde futuro son la misma comprobación.

## Matiz de verificación: grep sobre el fichero

Al comprobar que «ningún caso verde ejecuta un stub panificante», un grep del
literal `panic("not implemented")` sobre el fichero de pruebas no basta por sí
solo: el fichero lo **comenta** (los dobles de costura explican en comentarios
qué sustituyen) y el grep positivo casa con los comentarios. Mismo matiz que el
de la lectura del grep en
`vault/conocimiento/cierre-modulo-go-sin-red.md`: interpretar siempre qué
casa el grep antes de contarlas como cumplimiento o incumplimiento — aquí,
distinguir menciones en comentarios de ejecuciones reales, y verificar el rojo
con `go test` (exit 1 con las aserciones fallidas), no con grep.

## Evidencia

Producto verificado: commits `872d9a3` y `bcfaab8` sobre
`internal/e2e/e2e_test.go` en `build-the-decision-gate-terminal-demo-bu` /
`06`, árbol limpio en `bcfaab8`.

- Intento 1 (commit `872d9a3`): los 8 casos usaban dobles inyectados en las
  costuras de `MergeTool` (`caseTool` sustituye `CheckRules`/`Evaluate`/
  `Merged`/`Record`) y `go test ./internal/e2e` terminaba **en verde**.
  Rechazo del juez (intento 1): «la suite de pruebas no queda en rojo
  esperado: termina en verde en lugar de fallar» (`plan/.../stream-1/06.md`,
  línea 56).
- Intento 2 (commit `bcfaab8`): los 4 casos de tareas demo (T-1, T-2, T-3,
  T-4) ejecutan los stubs reales (`gate.CheckRules`/`gate.Evaluate` y
  `forge.Ledger` sin sustituir; solo el decisor es doble); `MergeBranch`
  recupera el pánico como `ErrInternal` (tools_merge.go, `defer/recover`) y
  los casos lo canalizan a su aserción de resultado. `go test ./internal/e2e`
  sale 1 con 4 FAIL (`status = "internal error", want
  "merged"/"confirm"/"denied"/...`) y 4 PASS que son solo costura con dobles
  inyectados: ningún verde ejecuta un stub panificante. Juez aprobado sobre
  `bcfaab8`.
- Antecedente del mismo criterio de debilitamiento en dirección «literal
  falso»: `vault/conocimiento/stubs-literal-exacto.md` (tareas 02 y 03;
  verificación de literales exactos con grep negativo de variantes).

## Tareas que la consumen

- `build-the-decision-gate-terminal-demo-bu` / `06`: pruebas end-to-end en
  rojo contra los stubs de `gate` y `forge`.
- Cualquier tarea futura que escriba pruebas TDD contra código pendiente de
  implementar en este repo.
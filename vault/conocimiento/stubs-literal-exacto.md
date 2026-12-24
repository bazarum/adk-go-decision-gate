---
name: stubs-literal-exacto
description: "Consultar al verificar un contrato textual (stubs con literal exacto, mensajes fijos): literal completo con comillas y acentos, cobertura de todos los ficheros que prometen el literal y comprobación negativa de variantes."
metadata:
  # tipo permitido: spec|decision|metodologia|pitfall|referencia|workflow|interfaz|pantalla|evidencia|historia
  tipo: decision
  marcas:
    - {id: 1d2a320c1e44, tipo: mencion, loop: 0, fecha: 2026-12-24T13:24:34.644307Z, objetivo: build-the-decision-gate-terminal-demo-bu, tarea: "06"}
  ultima_marca: 2026-12-24T13:24:34.644307Z
  ultimo_uso_loop: 0
---

# Verificación de contratos textuales: literal exacto, cobertura total y grep negativo

Decisión tomada durante `build-the-decision-gate-terminal-demo-bu` (tareas 02 y
03 de `plan/build-the-decision-gate-terminal-demo-bu/stream-1/`). El mismo
criterio de debilitamiento de verificación reapareció en dos tareas consecutivas
y fue corregido en ambas en pre-implementación (objeciones del guardián y de los
sabios, no rechazos del juez): comprobaciones parciales que aceptaban variantes
del contrato textual.

## El patrón

Toda comprobación de contrato textual (un literal que el código debe contener
tal cual) debe tener tres componentes:

1. **Literal completo.** Usar el texto íntegro, con comillas y acentos exactos.
   Para los stubs de esta demo, `panic("not implemented")`: comillas
   incluidas, mensaje en inglés y sin variación. Un grep que busque solo
   `not implemented` aceptaría `notImplemented`, `no implementado` o
   comentarios que mencionen la frase.
2. **Cobertura de todos los ficheros que prometen el literal.** No comprobar
   solo uno. En la tarea 03, `internal/gate/rules.go` (≥2 literales:
   `CheckRules` y `Evaluate`) e `internal/forge/ledger.go` (≥1 literal: los
   métodos del registro de integraciones); el criterio débil inicial solo
   miraba `rules.go`.
3. **Comprobación negativa de variantes.** Un grep amplio que debe listar
   *exactamente* los literales previstos y nada más:

   ```bash
   grep -rn 'not implemented' --include='*.go' internal/
   grep -rn 'notImplemented\|no implementado' --include='*.go' internal/  # debe salir vacío
   ```

   La comprobación negativa es la que bloquea variantes no anticipadas, no solo
   las nombradas en la lista.

## Por qué

Un literal débil («contiene la frase») verifica un subconjunto de lo que el
contrato exige: pasa con comentarios, con identifiers pegados y con traducciones.
El grep negativo sobre el fragmento raíz (`not implemented`) captura todas esas
variantes de golpe; enumerar variantes en la lista positiva es siempre incompleto.
El patrón es análogo al de la directiva `go` de la tarea 02: verificar el literal
completo (`1.26.12` comparado como versión, nunca `^go 1.26`) — caso concreto
codificado en `vault/conocimiento/cierre-modulo-go-sin-red.md` (commit `5809bb1`);
esta entrada generaliza el criterio a cualquier contrato textual.

## Evidencia

Producto verificado: commit `dd8fe43` (`feat: add package skeleton for forge,
gate and decider with exact-literal stubs`), árbol limpio.

- `grep -rn 'not implemented' --include='*.go' internal/` imprime exactamente
  los cuatro literales exactos `panic("not implemented")`: líneas 13 y 19 de
  `internal/gate/rules.go` (≥2 exigidos) y líneas 17 y 22 de
  `internal/forge/ledger.go` (≥1 exigido).
- `grep -rn 'notImplemented\|no implementado' --include='*.go' internal/` sale
  vacío en `dd8fe43`.
- Origen del criterio: regla 3 de «Restricciones» en
  `plan/build-the-decision-gate-terminal-demo-bu/stream-1/03.md` (línea 26) y su
  evidence de `[juez]` (línea 48). La objeción de pre-implementación (guardián,
  tarea 03) vetó `grep -c 'not implemented' internal/gate/rules.go` por aceptar
  variantes y por no cubrir `internal/forge/ledger.go`.
- Antecedente parcial vetado en la tarea 02: el patrón `^go 1.26` sobre la
  directiva `go` (ver `cierre-modulo-go-sin-red.md`, commit `5809bb1`).
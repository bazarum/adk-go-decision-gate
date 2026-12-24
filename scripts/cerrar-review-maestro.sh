#!/bin/sh
# Cierre de la review del maestro: valida el fichero de tarea y borra los
# tres ficheros hermanos de hallazgos del bloque [lisa].
# Uso: sh scripts/cerrar-review-maestro.sh <ruta-del-fichero-de-tarea.md>
# Contracto: ralph-loop skills maestro review. Si la validación falla,
# conserva los informes. El cierre se puede repetir con los informes ya ausentes.
set -eu

if [ "$#" -ne 1 ]; then
  echo "uso: sh scripts/cerrar-review-maestro.sh <ruta-del-fichero-de-tarea.md>" >&2
  exit 2
fi

task_file="$1"

if [ ! -f "$task_file" ]; then
  echo "error: no existe el fichero de tarea: $task_file" >&2
  exit 1
fi

# 1. Validar el fichero de tarea.
if ! ralph-loop inspect format-errors "$task_file"; then
  echo "error: format-errors reportó problemas en $task_file; se conservan los informes." >&2
  exit 1
fi
echo "validación OK: $task_file"

# 2. Borrar los tres ficheros hermanos de hallazgos (si existen).
dir=$(dirname "$task_file")
stem=$(basename "$task_file" .md)

removed=0
for angle in logs plan inventario; do
  sibling="$dir/${stem}-review-${angle}.md"
  if [ -f "$sibling" ]; then
    rm "$sibling"
    echo "borrado: $sibling"
    removed=$((removed + 1))
  else
    echo "ausente (nada que borrar): $sibling"
  fi
done

echo "cierre completado: $removed fichero(s) hermano(s) eliminado(s)."

# 3. Informar de las notas marcadas, ampliadas, recuperadas o creadas.
#    La síntesis anota el resultado en su propia evidencia; este script solo
#    deja constancia de que la decisión se informa en la iteración del cierre.
echo "informe de notas: ver la evidencia de la síntesis en $task_file (si no hubo construcciones encoladas, no hay notas marcadas, ampliadas, recuperadas ni creadas)."
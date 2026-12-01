# Selección de todos los convenios del filtro (versión 1.6.1)

Diseño aprobado por el usuario el 2026-12-01. Hoy el cuadrito de la tabla marca solo los 40 de la página y la selección se pierde al cambiar de página.

## Intención

Poder marcar y actuar sobre todos los convenios de la lista, no solo la página: descargar, exportar el paquete, generar el CSV, analizar con IA, archivar o borrar en lote.

## Qué se construye

- **El cuadrito sigue marcando la página** (marcar y desmarcar solo afecta a esos 40).
- **Nuevo botón en la barra de selección**: «Seleccionar los N del filtro», donde N es `total` del listado (el mismo número que «Descargar todo (N)»). Se muestra cuando hay más convenios que los de la página y no están todos marcados. Al pulsarlo se piden al servidor los ids de todo el filtro (incluido «sin filtro»: todos los de la lista, sin archivados, sin versiones anteriores) y se agregan a la selección.
- **La selección sobrevive a cambiar de página.** Cambiar filtro, búsqueda o vista la limpia, como hoy.
- Las acciones de la barra ya trabajan sobre `state.selected`, así que funcionan con la selección completa sin cambios; las destructivas siguen pidiendo confirmación con el número.
- **Go**: `Store.AllIDs(f ListFilter) ([]int64, error)` reutiliza las mismas condiciones de `List` (extraídas a un ayudante) sin paginar, y `App.ListConveniosIDs(f)` la expone.

## Reglas

- N y los ids salen del mismo filtro que pinta la lista; con búsqueda aproximada (el listado muestra «aproximado»), `AllIDs` cae al mismo respaldo que `List` para no devolver un número distinto.
- Nunca incluye archivados salvo que la vista sea Archivados, ni versiones anteriores salvo «incluir anteriores», igual que la lista.
- Un id que ya no existe al ejecutar la acción se omite, como hoy.

## Lo que no cambia

- El tamaño de página (40) y la paginación.
- El comportamiento de «Descargar todo (N)», que ya trabaja sobre el filtro sin selección.

## Pruebas

- **Go**: `AllIDs` devuelve los mismos convenios que cuenta `List` para el mismo filtro; respeta etiquetas, vigencia, archivados, versiones anteriores y búsqueda.
- **Interfaz (manual, playwright-cli)**: con dos páginas, marcar la página, pulsar «Seleccionar los N», ver el total en la barra, pasar de página y comprobar que las filas siguen marcadas; desmarcar una fila resta uno.

# Selección total Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Marcar con un botón todos los convenios del filtro (no solo la página) y conservar la selección entre páginas.

**Architecture:** Go expone los ids del filtro completo (`AllIDs`, reutilizando las condiciones de `List`); la barra de selección del frontend los agrega a `state.selected`, que ya alimenta todas las acciones en lote.

**Tech Stack:** Go 1.26, SQLite, Wails v2, JS sin compilación.

**Spec:** `docs/superpowers/specs/2026-12-01-seleccion-total-design.md`

## Global Constraints

- El tamaño de página sigue en 40.
- Las acciones destructivas siguen pidiendo confirmación con el número exacto.
- Versión 1.6.1 en `VERSION`, `appVersion` y `productVersion`, con su entrada en CHANGELOG.

## Review Focus

- Un filtro con más de una página: «Seleccionar los N» marca exactamente lo que cuenta la lista.
- Vista Archivados y «incluir anteriores»: no se cuelan convenios de la otra vista.
- Búsqueda aproximada: el botón no queda en cero cuando la lista sí muestra resultados.
- Desmarcar una fila después de seleccionar todo resta uno, no borra la selección.
- Ejecutar una acción en lote limpia la selección de lo que ya no está.

---

### Task 1: `AllIDs` en el store

**Files:**
- Modify: `internal/store/conventions.go` (extraer condiciones de `list`; nueva `AllIDs`)
- Test: `internal/store/selection_test.go` (nuevo)

**Interfaces:**
- Produces: `func (s *Store) AllIDs(f ListFilter) ([]int64, error)` — ids en orden de id, con las mismas condiciones que `List`, sin paginar, con el mismo respaldo aproximado de la búsqueda.

- [ ] **Step 1:** prueba: 45 convenios, `List` total=40+; `AllIDs` devuelve 45; con `Vigencia:"sin_fecha"` devuelve los mismos que `List.Total`; un archivado no aparece; `Archivados:true` solo lo trae a él; una versión anterior no aparece salvo `IncluirAnteriores`; una etiqueta filtra igual.
- [ ] **Step 2:** falla (no existe).
- [ ] **Step 3:** extraer a `listWhere(f ListFilter, fts string) (from, where string, args []interface{}, archivo string, err error)` y usarlo en `list` y en `AllIDs` (SELECT c.id, mismo WHERE, ORDER BY c.id, con el respaldo `ftsQueryAny` si el estricto da cero).
- [ ] **Step 4:** pasan también las pruebas existentes del store.
- [ ] **Step 5:** commit.

### Task 2: Exponerlo y usarlo en la barra

**Files:**
- Modify: `app.go` (`ListConveniosIDs`)
- Modify: `frontend/dist/index.html` (botón `#bulk-select-all` en `#bulk-bar`)
- Modify: `frontend/dist/app.js` (`onSelectAll`, `onPagination`, `syncSelectionUI`, `loadList`)

- [ ] `App.ListConveniosIDs(f store.ListFilter) ([]int64, error)` → `a.store.AllIDs(f)`.
- [ ] `onPagination` usa `loadList({ preserveSelection: true })`; `loadList` deja de descartar los ids que no están en la página.
- [ ] El cuadrito marca y desmarca solo la página (desmarcar no vacía el resto).
- [ ] `syncSelectionUI` muestra «Seleccionar los N del filtro» cuando `total > items.length` y no están todos; al pulsarlo pide `ListConveniosIDs(state.filters)`, agrega, re-renderiza filas y actualiza el conteo.
- [ ] Verificación manual con playwright-cli (stub de 45 convenios en dos páginas).

### Task 3: Versión 1.6.1 y documentación

- [ ] CHANGELOG y `EGM.md` (métodos: 56, `ListConveniosIDs`) y `frontend/dist/EGM.md`.
- [ ] Versión en los tres archivos; pruebas de Go e interfaz en verde.

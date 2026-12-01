package store

import (
	"fmt"
	"testing"
)

// AllIDs devuelve exactamente los convenios que cuenta la lista con el mismo
// filtro, sin paginar.
func TestAllIDsMatchesListTotal(t *testing.T) {
	st, _ := testStore(t)
	var ids []int64
	for i := 0; i < 45; i++ {
		ids = append(ids, insertSample(t, st, fmt.Sprintf("convenio %d", i)))
	}
	res, err := st.List(ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 45 || len(res.Items) != 40 {
		t.Fatalf("lista: total=%d items=%d", res.Total, len(res.Items))
	}
	all, err := st.AllIDs(ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != res.Total {
		t.Fatalf("AllIDs=%d, lista=%d", len(all), res.Total)
	}

	// Un filtro de vigencia coincide con lo que cuenta la lista.
	if err := st.Update(ConventionInput{ID: ids[0], Dependencia: "Con fecha", FechaVigencia: "2030-01-01"}); err != nil {
		t.Fatal(err)
	}
	f := ListFilter{Vigencia: "vigentes"}
	res, _ = st.List(f)
	all, _ = st.AllIDs(f)
	if len(all) != res.Total || len(all) != 1 || all[0] != ids[0] {
		t.Fatalf("filtro vigentes: AllIDs=%v total=%d", all, res.Total)
	}

	// Etiquetas.
	tag := tagID(t, st, "estado", "Guerrero")
	if err := st.ReplaceTags(ids[1], []int64{tag}, true); err != nil {
		t.Fatal(err)
	}
	f = ListFilter{TagIDs: []int64{tag}}
	res, _ = st.List(f)
	all, _ = st.AllIDs(f)
	if len(all) != res.Total || len(all) != 1 || all[0] != ids[1] {
		t.Fatalf("filtro etiqueta: AllIDs=%v total=%d", all, res.Total)
	}
}

// Archivados y versiones anteriores se comportan igual que en la lista.
func TestAllIDsRespectsArchivedAndVersions(t *testing.T) {
	st, _ := testStore(t)
	a := insertSample(t, st, "uno")
	b := insertSample(t, st, "dos")
	if _, err := st.SetArchived([]int64{b}, true); err != nil {
		t.Fatal(err)
	}
	all, _ := st.AllIDs(ListFilter{})
	if len(all) != 1 || all[0] != a {
		t.Fatalf("archivado se coló: %v", all)
	}
	if all, _ = st.AllIDs(ListFilter{Archivados: true}); len(all) != 1 || all[0] != b {
		t.Fatalf("vista archivados: %v", all)
	}
	viejo := insertSample(t, st, "tres")
	nuevo := insertSample(t, st, "cuatro")
	if err := st.LinkVersion(viejo, nuevo); err != nil {
		t.Fatal(err)
	}
	all, _ = st.AllIDs(ListFilter{})
	if len(all) != 2 || all[0] != a || all[1] != nuevo {
		t.Fatalf("versión anterior en la lista principal: %v", all)
	}
	all, _ = st.AllIDs(ListFilter{IncluirAnteriores: true})
	if len(all) != 3 {
		t.Fatalf("con anteriores: %v", all)
	}
}

// La búsqueda usa el mismo respaldo aproximado que la lista.
func TestAllIDsApproximateSearch(t *testing.T) {
	st, _ := testStore(t)
	id := insertSample(t, st, "Convenio de colaboración académica en materia de turismo.")
	if err := st.Update(ConventionInput{ID: id, Dependencia: "Hotel Princess"}); err != nil {
		t.Fatal(err)
	}
	f := ListFilter{Query: "turismo inexistente"}
	res, err := st.List(f)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := st.AllIDs(f)
	if res.Total != 1 || !res.Aproximado || len(all) != 1 || all[0] != id {
		t.Fatalf("aproximada: AllIDs=%v total=%d aproximado=%v", all, res.Total, res.Aproximado)
	}
}

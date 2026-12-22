package filmes

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestFilmes(t *testing.T) {
	db, err := Abrir(filepath.Join(t.TempDir(), "f.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i, f := range []Filme{{Titulo: "Central do Brasil", Nota: 10}, {Titulo: "Z", Nota: 7}, {Titulo: "Copo d'agua", Nota: 7}, {Titulo: "Ruim", Nota: 2}} {
		id, err := Incluir(db, f)
		if err != nil || id != int64(i+1) {
			t.Fatalf("Incluir(%+v) devolveu %d e %v; o certo e %d e nil", f, id, err, i+1)
		}
	}
	if _, err := Incluir(db, Filme{Titulo: "x", Nota: 11}); err == nil {
		t.Errorf("Incluir com nota 11 deveria devolver o erro do banco")
	}
	if n, err := Contar(db); n != 4 || err != nil {
		t.Errorf("Contar devolveu %d e %v; o certo e 4 e nil", n, err)
	}
	lista, err := Listar(db, 7)
	certo := []Filme{{1, "Central do Brasil", 10}, {3, "Copo d'agua", 7}, {2, "Z", 7}}
	if err != nil || !slices.Equal(lista, certo) {
		t.Errorf("Listar(7) devolveu %+v e %v; o certo e %+v", lista, err, certo)
	}
	db.Close()
	if _, err := Listar(db, 0); err == nil {
		t.Errorf("com o banco fechado, Listar deveria devolver um erro")
	}
	if _, err := Contar(db); err == nil {
		t.Errorf("com o banco fechado, Contar deveria devolver um erro")
	}
}

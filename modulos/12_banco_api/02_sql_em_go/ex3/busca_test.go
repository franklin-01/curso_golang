package busca

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBuscar(t *testing.T) {
	db, err := Exemplo(filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	n := func(x int) *int { return &x }
	for _, c := range []struct {
		nome   string
		filtro Filtro
		certo  string
	}{
		{"sem filtro", Filtro{}, "a_b,bolo,cafe,copo d'agua,pao,suco 100% uva,vela"},
		{"parte do nome", Filtro{Nome: "a"}, "a_b,cafe,copo d'agua,pao,suco 100% uva,vela"},
		{"% e uma letra", Filtro{Nome: "%"}, "suco 100% uva"},
		{"_ e uma letra", Filtro{Nome: "_"}, "a_b"},
		{"aspas", Filtro{Nome: "d'a"}, "copo d'agua"},
		{"injecao no nome", Filtro{Nome: "x' OR '1'='1"}, ""},
		{"minimo 0", Filtro{Minimo: n(0), Maximo: n(0)}, "a_b"},
		{"faixa de preco", Filtro{Minimo: n(100), Maximo: n(900), Ordem: "preco"}, "copo d'agua,pao,vela,suco 100% uva"},
		{"mais caros", Filtro{Ordem: "-preco", Limite: 3}, "bolo,cafe,suco 100% uva"},
		{"uma categoria", Filtro{Categorias: []string{"padaria"}}, "bolo,pao"},
		{"duas categorias", Filtro{Categorias: []string{"padaria", "bebida"}, Maximo: n(1000)}, "pao,suco 100% uva"},
		{"injecao na categoria", Filtro{Categorias: []string{"x') OR ('1'='1"}}, ""},
		{"sem categoria", Filtro{SemCategoria: true}, "copo d'agua,vela"},
		{"tudo junto", Filtro{Nome: "a", Minimo: n(50), Maximo: n(2000), Categorias: []string{"bebida", "padaria"}, Ordem: "-preco", Limite: 2}, "cafe,suco 100% uva"},
	} {
		lista, err := Buscar(db, c.filtro)
		var nomes []string
		for _, p := range lista {
			nomes = append(nomes, p.Nome)
		}
		if r := strings.Join(nomes, ","); r != c.certo || err != nil {
			t.Errorf("%s: vieram %q e %v; o certo e %q", c.nome, r, err, c.certo)
		}
	}
	lista, _ := Buscar(db, Filtro{Nome: "vela"})
	if len(lista) != 1 || lista[0] != (Produto{5, "vela", "", 300}) {
		t.Errorf("a vela veio como %+v", lista)
	}
	for _, ordem := range []string{"cor", "nome; DROP TABLE produtos", "PRECO"} {
		if _, err := Buscar(db, Filtro{Ordem: ordem}); err == nil || strings.Contains(err.Error(), "SQL") {
			t.Errorf("a ordem %q deveria ser recusada antes de chegar ao banco; o erro foi %v", ordem, err)
		}
	}
}

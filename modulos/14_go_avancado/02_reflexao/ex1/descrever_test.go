package descrever

import "testing"

type Reais int

type Autor struct{ Nome string }

type Livro struct {
	Titulo  string
	Paginas int
	Autor   *Autor
	notas   string
}

type nome string

func TestDescrever(t *testing.T) {
	for _, c := range []struct {
		v     any
		certo string
	}{
		{42, "int 42"}, {int64(-5), "int64 -5"}, {Reais(5), "descrever.Reais 5"}, {"oi \"x\"", `string "oi \"x\""`}, {nome("a"), `descrever.nome "a"`}, {true, "bool true"},
		{[]int{1, 2}, "[]int com 2 itens"}, {[]string(nil), "[]string com 0 itens"}, {[3]bool{}, "[3]bool com 3 itens"}, {map[string]int{"a": 1}, "map[string]int com 1 itens"},
		{nil, "nil"}, {make(chan int), "chan int"}, {func() {}, "func()"}, {Autor{}, `descrever.Autor {Nome: string ""}`}, {struct{}{}, "struct {} {}"},
		{Livro{"Go", 200, nil, "x"}, `descrever.Livro {Titulo: string "Go", Paginas: int 200, Autor: *descrever.Autor nil}`},
		{&Livro{Titulo: "Go", Autor: &Autor{"Ana"}}, `*descrever.Livro -> descrever.Livro {Titulo: string "Go", Paginas: int 0, Autor: *descrever.Autor -> descrever.Autor {Nome: string "Ana"}}`},
		{(*Livro)(nil), "*descrever.Livro nil"},
	} {
		if s := Descrever(c.v); s != c.certo {
			t.Errorf("Descrever deu\n%s\no certo e\n%s", s, c.certo)
		}
	}
}

package encadear

import (
	"fmt"
	"iter"
	"slices"
	"testing"
)

// naturais conta quantos valores foram pedidos.
func naturais(pedidos *int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; ; i++ {
			*pedidos++
			if !yield(i) {
				return
			}
		}
	}
}

func ver[T any](t *testing.T, nome string, s iter.Seq[T], certo string) {
	t.Helper()
	for vez := 1; vez <= 2; vez++ {
		if r := fmt.Sprint(slices.Collect(s)); r != certo {
			t.Errorf("%s, na vez %d, deu %s; o certo e %s", nome, vez, r, certo)
		}
	}
}

func TestFuncoes(t *testing.T) {
	s := slices.Values([]int{1, 2, 3, 4, 5})
	par := func(n int) bool { return n%2 == 0 }
	ver(t, "Transformar", Transformar(s, func(n int) string { return fmt.Sprint("n", n) }), "[n1 n2 n3 n4 n5]")
	ver(t, "Filtrar", Filtrar(s, par), "[2 4]")
	ver(t, "Primeiros(2)", Primeiros(s, 2), "[1 2]")
	ver(t, "Primeiros(9)", Primeiros(s, 9), "[1 2 3 4 5]")
	ver(t, "Primeiros(-1)", Primeiros(s, -1), "[]")
	ver(t, "Pular(2)", Pular(s, 2), "[3 4 5]")
	ver(t, "Pular(9)", Pular(s, 9), "[]")
	ver(t, "Enquanto", Enquanto(slices.Values([]int{1, 2, 9, 1}), func(n int) bool { return n < 5 }), "[1 2]")
	ver(t, "Juntar", Juntar(s, Primeiros(s, 1), s), "[1 2 3 4 5 1 1 2 3 4 5]")
	ver(t, "Juntar de nada", Juntar[int](), "[]")
	for vez := 1; vez <= 2; vez++ {
		r := ""
		for i, v := range Numerar(slices.Values([]string{"a", "b", "c"})) {
			if r += fmt.Sprint(i, v, " "); i == 1 {
				break
			}
		}
		if r != "0a 1b " {
			t.Errorf("Numerar com break, na vez %d, deu %q", vez, r)
		}
	}
}

func TestSoOPreciso(t *testing.T) {
	par := func(n int) bool { return n%2 == 0 }
	for _, c := range []struct {
		nome    string
		linha   func(iter.Seq[int]) iter.Seq[int]
		certo   string
		pedidos int
	}{
		{"Primeiros(3)", func(s iter.Seq[int]) iter.Seq[int] { return Primeiros(s, 3) }, "[1 2 3]", 3},
		{"Primeiros(0)", func(s iter.Seq[int]) iter.Seq[int] { return Primeiros(s, 0) }, "[]", 0},
		{"Primeiros(Filtrar)", func(s iter.Seq[int]) iter.Seq[int] { return Primeiros(Filtrar(s, par), 3) }, "[2 4 6]", 6},
		{"Enquanto", func(s iter.Seq[int]) iter.Seq[int] { return Enquanto(s, func(n int) bool { return n < 4 }) }, "[1 2 3]", 4},
		{"Primeiros(Pular)", func(s iter.Seq[int]) iter.Seq[int] { return Primeiros(Pular(s, 2), 2) }, "[3 4]", 4},
		{"Primeiros(Juntar)", func(s iter.Seq[int]) iter.Seq[int] { return Primeiros(Juntar(s, s), 2) }, "[1 2]", 2},
		{"Primeiros(Transformar)", func(s iter.Seq[int]) iter.Seq[int] {
			return Primeiros(Transformar(s, func(n int) int { return -n }), 2)
		}, "[-1 -2]", 2},
	} {
		pedidos := 0
		r := fmt.Sprint(slices.Collect(c.linha(naturais(&pedidos))))
		if r != c.certo || pedidos != c.pedidos {
			t.Errorf("%s deu %s, com %d pedidos; o certo e %s, com %d", c.nome, r, pedidos, c.certo, c.pedidos)
		}
	}
}

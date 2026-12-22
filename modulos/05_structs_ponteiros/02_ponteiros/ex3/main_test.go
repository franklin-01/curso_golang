package main

import "testing"

func TestPromocao(t *testing.T) {
	l := []Produto{{Nome: "a", Preco: 5}, {Nome: "b", Preco: 50}, {Nome: "c", Preco: 20}}
	m := maisCaro(l)
	if m == nil || m.Nome != "b" {
		t.Fatalf("maisCaro nao devolveu o produto b")
	}
	if !aplicarDesconto(m, 50) || l[1].Preco != 25 || !l[1].Promocao {
		t.Errorf("o item do slice deveria ter mudado: %+v (o ponteiro e de uma copia?)", l[1])
	}
	for _, p := range []float64{0, -5, 91} {
		if aplicarDesconto(&l[0], p) || l[0].Preco != 5 || l[0].Promocao {
			t.Errorf("o percentual %v deveria ser recusado: %+v", p, l[0])
		}
	}
	if maisCaro(nil) != nil {
		t.Errorf("maisCaro de lista vazia deve devolver nil")
	}
}

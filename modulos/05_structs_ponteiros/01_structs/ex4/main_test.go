package main

import "testing"

func TestGastos(t *testing.T) {
	g, ok := lerGasto(" Natal ; hotel ; 99.5 ")
	if !ok || g != (Gasto{Cidade: "Natal", Categoria: "hotel", Valor: 99.5}) {
		t.Errorf("lerGasto devolveu %+v e %v", g, ok)
	}
	for _, linha := range []string{"", "a;b", "a;b;x", "a;b;0", "a;b;-1", "a;b;1;c"} {
		if _, ok := lerGasto(linha); ok {
			t.Errorf("lerGasto(%q) devolveu true; o certo e false", linha)
		}
	}
	m := resumir([]Gasto{{"X", "a", 10}, {"Y", "a", 1}, {"X", "b", 5}})
	if len(m) != 2 || m["X"] != (Resumo{Quantidade: 2, Total: 15}) {
		t.Errorf("resumir devolveu %+v", m)
	}
}

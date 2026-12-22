package main

import "testing"

func TestEstoque(t *testing.T) {
	e := map[string]int{"cola": 2}
	entrada(e, "cola", 3)
	entrada(e, "lapis", 0)
	if n, ok := consultar(e, "cola"); n != 5 || !ok {
		t.Errorf("consultar(cola) devolveu %d e %v; o certo e 5 e true", n, ok)
	}
	if n, ok := consultar(e, "lapis"); n != 0 || !ok {
		t.Errorf("lapis existe com quantidade 0, mas consultar devolveu %d e %v", n, ok)
	}
	retirar(e, "cola")
	if _, ok := consultar(e, "cola"); ok {
		t.Errorf("cola foi retirada, mas ainda aparece no estoque")
	}
}

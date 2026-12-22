package main

import "testing"

func TestBuscarPreco(t *testing.T) {
	p := map[string]float64{"cola": 4, "amostra": 0}
	if r, ok := buscarPreco(p, "cola", 9); r != 36 || !ok {
		t.Errorf("9 colas de 4: devolveu %v e %v; o certo e 36 e true", r, ok)
	}
	if r, ok := buscarPreco(p, "cola", 10); r != 36 || !ok {
		t.Errorf("10 colas de 4: devolveu %v e %v; o certo e 36 e true", r, ok)
	}
	if r, ok := buscarPreco(p, "amostra", 1); r != 0 || !ok {
		t.Errorf("a amostra gratis existe, mas devolveu %v e %v", r, ok)
	}
	if _, ok := buscarPreco(p, "nada", 1); ok {
		t.Errorf("um produto que nao existe devolveu true")
	}
	if _, ok := buscarPreco(p, "cola", 0); ok {
		t.Errorf("quantidade 0 devolveu true")
	}
}

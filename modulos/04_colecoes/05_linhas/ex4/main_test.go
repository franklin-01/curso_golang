package main

import "testing"

func TestLerVenda(t *testing.T) {
	if p, v, ok := lerVenda(" cola ; 3 ; 1.50"); p != "cola" || v != 4.5 || !ok {
		t.Errorf("lerVenda(\" cola ; 3 ; 1.50\") devolveu %q %v %v; o certo e \"cola\" 4.5 true", p, v, ok)
	}
	for _, linha := range []string{"", "cola", "cola;1", "cola;x;1", "cola;1;x", "cola;0;1", "cola;1;1;1"} {
		if _, _, ok := lerVenda(linha); ok {
			t.Errorf("lerVenda(%q) devolveu true; o certo e false", linha)
		}
	}
}

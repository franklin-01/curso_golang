package main

import "testing"

func TestAluno(t *testing.T) {
	if r := media(6, 7, 8); r != 7 {
		t.Errorf("media(6, 7, 8) devolveu %v; o certo e 7", r)
	}
	for m, certo := range map[float64]string{7: "aprovado", 6.9: "recuperacao", 5: "recuperacao", 4.9: "reprovado"} {
		if r := situacao(m); r != certo {
			t.Errorf("situacao(%v) devolveu %q; o certo e %q", m, r, certo)
		}
	}
}

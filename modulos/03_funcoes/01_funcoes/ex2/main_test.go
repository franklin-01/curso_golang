package main

import "testing"

func TestFuncoes(t *testing.T) {
	if r := areaRetangulo(4, 2.5); r != 10 {
		t.Errorf("areaRetangulo(4, 2.5) devolveu %v; o certo e 10", r)
	}
	if r := saudacao("Rui"); r != "Ola, Rui!" {
		t.Errorf("saudacao(\"Rui\") devolveu %q; o certo e \"Ola, Rui!\"", r)
	}
	linha()
}

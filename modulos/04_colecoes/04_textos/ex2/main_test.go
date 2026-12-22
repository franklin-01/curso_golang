package main

import "testing"

func TestAnalisar(t *testing.T) {
	if l, d, v := analisar("Ação 10!"); l != 4 || d != 2 || v != 2 {
		t.Errorf("analisar(\"Ação 10!\") devolveu %d %d %d; o certo e 4 letras, 2 digitos, 2 vogais", l, d, v)
	}
	if l, d, v := analisar(""); l+d+v != 0 {
		t.Errorf("analisar(\"\") devolveu %d %d %d; o certo e tudo zero", l, d, v)
	}
}

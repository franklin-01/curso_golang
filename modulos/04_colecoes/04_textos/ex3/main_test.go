package main

import "testing"

func TestPalindromo(t *testing.T) {
	if r := limpar("Olá, Ana 2!"); r != "oláana2" {
		t.Errorf("limpar(\"Olá, Ana 2!\") devolveu %q; o certo e \"oláana2\"", r)
	}
	if r := inverter("pão"); r != "oãp" {
		t.Errorf("inverter(\"pão\") devolveu %q; o certo e \"oãp\"", r)
	}
	for texto, certo := range map[string]bool{"Arara": true, "12 21": true, "ab": false, "": false, "?!": false, "é e é": true} {
		if r := ehPalindromo(texto); r != certo {
			t.Errorf("ehPalindromo(%q) devolveu %v; o certo e %v", texto, r, certo)
		}
	}
}

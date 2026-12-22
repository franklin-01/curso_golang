package main

import "testing"

func TestTitulo(t *testing.T) {
	for entrada, certo := range map[string]string{" ola ": "== OLA ==", "Até já": "== ATÉ JÁ =="} {
		if r := titulo(entrada); r != certo {
			t.Errorf("titulo(%q) devolveu %q; o certo e %q", entrada, r, certo)
		}
	}
}

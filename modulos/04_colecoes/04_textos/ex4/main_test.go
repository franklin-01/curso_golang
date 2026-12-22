package main

import "testing"

func TestCifra(t *testing.T) {
	casos := []struct {
		texto string
		chave int
		certo string
	}{
		{"abc xyz", 3, "def abc"}, {"Ola, Rui!", 1, "Pmb, Svj!"},
		{"abc", 26, "abc"}, {"abc", 29, "def"}, {"abc", -1, "zab"}, {"pão", 1, "qãp"},
	}
	for _, c := range casos {
		r := cifrar(c.texto, c.chave)
		if r != c.certo {
			t.Errorf("cifrar(%q, %d) devolveu %q; o certo e %q", c.texto, c.chave, r, c.certo)
		}
		if v := decifrar(c.certo, c.chave); v != c.texto {
			t.Errorf("decifrar(%q, %d) devolveu %q; o certo e %q", c.certo, c.chave, v, c.texto)
		}
	}
}

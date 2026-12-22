package main

import "testing"

func TestDescrever(t *testing.T) {
	for _, c := range []struct {
		v     any
		certo string
	}{{false, "falso"}, {"maçã", `texto com 4 letras: "maçã"`}, {[]int{}, "lista com 0 numeros"}, {int64(1), "desconhecido: int64"}, {[]string{}, "desconhecido: []string"}} {
		if r := descrever(c.v); r != c.certo {
			t.Errorf("descrever(%#v) devolveu %q; o certo e %q", c.v, r, c.certo)
		}
	}
}

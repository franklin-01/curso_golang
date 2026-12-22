package main

import "testing"

func TestLerNota(t *testing.T) {
	for _, texto := range []string{"0", "10", "7.5"} {
		if _, err := lerNota(texto); err != nil {
			t.Errorf("lerNota(%q) devolveu o erro %v; o certo e nil", texto, err)
		}
	}
	for texto, certo := range map[string]string{"x": `nota invalida: "x"`, "": `nota invalida: ""`, "-1": "nota fora de 0 a 10: -1", "10.1": "nota fora de 0 a 10: 10.1"} {
		_, err := lerNota(texto)
		if err == nil || err.Error() != certo {
			t.Errorf("lerNota(%q) devolveu o erro %v; o certo e %s", texto, err, certo)
		}
	}
}

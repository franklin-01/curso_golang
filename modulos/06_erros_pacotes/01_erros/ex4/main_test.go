package main

import "testing"

func TestCalcular(t *testing.T) {
	for linha, certo := range map[string]float64{"10 / 4": 2.5, "2 + 3": 5, " 2  *  3 ": 6, "2 - 3": -1} {
		if r, err := calcular(linha); err != nil || r != certo {
			t.Errorf("calcular(%q) devolveu %v e %v; o certo e %v e nil", linha, r, err, certo)
		}
	}
	for linha, certo := range map[string]string{
		"10 /": `formato invalido: "10 /"`, "x + 1": `numero invalido: "x"`, "1 + y": `numero invalido: "y"`,
		"1 ? 2": `operador invalido: "?"`, "1 / 0": "divisao por zero", "x ? 1": `numero invalido: "x"`,
	} {
		if _, err := calcular(linha); err == nil || err.Error() != certo {
			t.Errorf("calcular(%q) devolveu o erro %v; o certo e %s", linha, err, certo)
		}
	}
}

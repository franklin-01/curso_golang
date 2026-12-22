package main

import "testing"

func TestExpr(t *testing.T) {
	valores := map[string]float64{"x": 5}
	for texto, certo := range map[string]float64{"7": 7, "x": 5, "- 1 x": -4, "* + 2 x 3": 21, "/ 9 - 5 3": 4.5, "+ 1 + 2 + 3 4": 10} {
		e, err := Ler(texto)
		if err != nil {
			t.Errorf("Ler(%q) devolveu o erro %v", texto, err)
			continue
		}
		if r, err := e.Calcular(valores); r != certo || err != nil {
			t.Errorf("%q deu %v e %v; o certo e %v e nil", texto, r, err, certo)
		}
	}
	for texto, certo := range map[string]string{"": "expressao incompleta", "+ 2": "expressao incompleta", "+ 1 2 4": "sobrou texto: 4",
		"$": `simbolo invalido: "$"`, "+ 1 X9": `simbolo invalido: "X9"`} {
		if _, err := Ler(texto); err == nil || err.Error() != certo {
			t.Errorf("Ler(%q) devolveu o erro %v; o certo e %s", texto, err, certo)
		}
	}
	for texto, certo := range map[string]string{"+ 1 y": "variavel sem valor: y", "* 2 / 1 0": "divisao por zero"} {
		e, err := Ler(texto)
		if err != nil {
			t.Errorf("Ler(%q) devolveu o erro %v", texto, err)
			continue
		}
		if _, err := e.Calcular(valores); err == nil || err.Error() != certo {
			t.Errorf("Calcular de %q devolveu o erro %v; o certo e %s", texto, err, certo)
		}
	}
	if e, _ := Ler("- * 2.5 x / 1 4"); e == nil || e.String() != "((2.5 * x) - (1 / 4))" {
		t.Errorf("String() devolveu %v", e)
	}
}

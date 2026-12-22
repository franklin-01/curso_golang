package imc

import "testing"

func TestFaixa(t *testing.T) {
	casos := []struct {
		nome     string
		imc      float64
		esperado string
	}{
		{"bem abaixo", 17, "abaixo do peso"},
		{"quase normal", 18.4, "abaixo do peso"},
		{"inicio do normal", 18.5, "normal"},
		{"normal", 22, "normal"},
		{"fim do normal", 24.9, "normal"},
		{"inicio do sobrepeso", 25, "sobrepeso"},
		{"fim do sobrepeso", 29.9, "sobrepeso"},
		{"inicio da obesidade", 30, "obesidade"},
		{"obesidade", 35, "obesidade"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if r := Faixa(c.imc); r != c.esperado {
				t.Errorf("Faixa(%v) = %q; esperado %q", c.imc, r, c.esperado)
			}
		})
	}
}

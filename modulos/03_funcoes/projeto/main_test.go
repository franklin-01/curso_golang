package main

import "testing"

func TestDividir(t *testing.T) {
	if r, ok := dividir(9, 2); r != 4.5 || !ok {
		t.Errorf("dividir(9, 2) devolveu %v e %v; o certo e 4.5 e true", r, ok)
	}
	if _, ok := dividir(9, 0); ok {
		t.Errorf("dividir(9, 0) devolveu true; o certo e false")
	}
}

func TestPotencia(t *testing.T) {
	if r := potencia(2, 10); r != 1024 {
		t.Errorf("potencia(2, 10) devolveu %v; o certo e 1024", r)
	}
	if r := potencia(5, 0); r != 1 {
		t.Errorf("potencia(5, 0) devolveu %v; o certo e 1", r)
	}
	if r := potencia(-2, 3); r != -8 {
		t.Errorf("potencia(-2, 3) devolveu %v; o certo e -8", r)
	}
}

func TestCalcular(t *testing.T) {
	casos := []struct {
		a     float64
		op    string
		b     float64
		certo float64
		erro  string
	}{
		{2, "+", 3, 5, ""}, {2, "-", 3, -1, ""}, {2, "*", 3, 6, ""},
		{3, "/", 2, 1.5, ""}, {3, "^", 2, 9, ""},
		{3, "/", 0, 0, "divisao por zero"}, {3, "?", 2, 0, "operador invalido"},
	}
	for _, c := range casos {
		r, erro := calcular(c.a, c.op, c.b)
		if erro != c.erro || (erro == "" && r != c.certo) {
			t.Errorf("calcular(%v, %q, %v) devolveu %v e %q; o certo e %v e %q", c.a, c.op, c.b, r, erro, c.certo, c.erro)
		}
	}
}

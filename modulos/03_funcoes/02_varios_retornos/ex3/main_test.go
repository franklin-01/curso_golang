package main

import "testing"

func TestDividir(t *testing.T) {
	if r, ok := dividir(9, 2); r != 4.5 || !ok {
		t.Errorf("dividir(9, 2) devolveu %v e %v; o certo e 4.5 e true", r, ok)
	}
	if _, ok := dividir(9, 0); ok {
		t.Errorf("dividir(9, 0) devolveu true; o certo e false")
	}
	if r := descrever(1, 0); r != "1.00 / 0.00 = impossivel" {
		t.Errorf("descrever(1, 0) devolveu %q", r)
	}
	if r := descrever(3, 2); r != "3.00 / 2.00 = 1.50" {
		t.Errorf("descrever(3, 2) devolveu %q", r)
	}
}

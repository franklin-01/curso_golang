package main

import "testing"

func TestPonteiros(t *testing.T) {
	a, b := 7, 9
	trocar(&a, &b)
	if a != 9 || b != 7 {
		t.Errorf("trocar deixou a = %d e b = %d; o certo e 9 e 7", a, b)
	}
	if !zerar(&a) || a != 0 {
		t.Errorf("zerar nao colocou 0 na variavel")
	}
	if zerar(nil) {
		t.Errorf("zerar(nil) devolveu true; o certo e false")
	}
}

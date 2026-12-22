package main

import "testing"

func TestDividir(t *testing.T) {
	r, err := dividir(9, 2)
	if err != nil || r != 4.5 {
		t.Errorf("dividir(9, 2) devolveu %v e %v; o certo e 4.5 e nil", r, err)
	}
	_, err = dividir(1, 0)
	if err == nil {
		t.Fatalf("dividir(1, 0) devolveu nil no lugar do erro")
	}
	if err.Error() != "divisao por zero" {
		t.Errorf("a mensagem e %q; o certo e \"divisao por zero\"", err)
	}
}

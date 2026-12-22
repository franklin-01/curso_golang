package imc

import "testing"

func TestAbaixo(t *testing.T) {
	r := Faixa(17)
	if r != "abaixo do peso" {
		t.Errorf("Faixa(17) = %q; esperado \"abaixo do peso\"", r)
	}
}

func TestNormal(t *testing.T) {
	r := Faixa(22)
	if r != "normal" {
		t.Errorf("Faixa(22) = %q; esperado \"normal\"", r)
	}
}

func TestObesidade(t *testing.T) {
	r := Faixa(35)
	if r != "obesidade" {
		t.Errorf("Faixa(35) = %q; esperado \"obesidade\"", r)
	}
}

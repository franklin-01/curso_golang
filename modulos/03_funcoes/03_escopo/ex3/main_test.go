package main

import "testing"

func TestConta(t *testing.T) {
	if r := creditar(10, 5); r != 15 {
		t.Errorf("creditar(10, 5) devolveu %v; o certo e 15", r)
	}
	if r, ok := debitar(10, 10); r != 0 || !ok {
		t.Errorf("debitar(10, 10) devolveu %v e %v; o certo e 0 e true", r, ok)
	}
	if r, ok := debitar(10, 11); r != 10 || ok {
		t.Errorf("debitar(10, 11) devolveu %v e %v; o certo e 10 e false", r, ok)
	}
}

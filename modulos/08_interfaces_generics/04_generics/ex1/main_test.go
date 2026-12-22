package main

import "testing"

type nota int

func TestMenor(t *testing.T) {
	if v, ok := Menor([]nota{3, 1, 2}); v != 1 || !ok {
		t.Errorf("Menor devolveu %v e %v; o certo e 1 e true", v, ok)
	}
	if v, ok := Menor([]float64{}); v != 0 || ok {
		t.Errorf("Menor de uma lista vazia devolveu %v e %v; o certo e 0 e false", v, ok)
	}
}

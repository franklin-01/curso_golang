package main

import (
	"fmt"
	"testing"
)

func TestMediana(t *testing.T) {
	s := []float64{9, 2, 7, 4}
	if r, ok := mediana(s); r != 5.5 || !ok {
		t.Errorf("mediana([9 2 7 4]) devolveu %v e %v; o certo e 5.5 e true", r, ok)
	}
	if r, _ := mediana([]float64{8}); r != 8 {
		t.Errorf("mediana([8]) devolveu %v; o certo e 8", r)
	}
	if _, ok := mediana(nil); ok {
		t.Errorf("mediana de lista vazia deve devolver false")
	}
	if r := fmt.Sprint(podio(s, 2)); r != "[9 7]" {
		t.Errorf("podio([9 2 7 4], 2) devolveu %s; o certo e [9 7]", r)
	}
	if r := podio(s, 10); len(r) != 4 {
		t.Errorf("podio com n maior que a lista devolveu %v", r)
	}
	if fmt.Sprint(s) != "[9 2 7 4]" {
		t.Errorf("a lista original mudou para %v", s)
	}
}

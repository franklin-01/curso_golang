package main

import (
	"fmt"
	"testing"
)

func TestMediaFiltrar(t *testing.T) {
	if r := media([]float64{1, 2, 6}); r != 3 {
		t.Errorf("media([1 2 6]) devolveu %v; o certo e 3", r)
	}
	if r := media(nil); r != 0 {
		t.Errorf("media de lista vazia devolveu %v; o certo e 0", r)
	}
	s := []float64{5, 1, 8}
	r := filtrar(s, func(v float64) bool { return v > 4 })
	if fmt.Sprint(r) != "[5 8]" {
		t.Errorf("filtrar os maiores que 4 em [5 1 8] devolveu %v; o certo e [5 8]", r)
	}
	if fmt.Sprint(s) != "[5 1 8]" {
		t.Errorf("filtrar mudou o slice original para %v", s)
	}
}

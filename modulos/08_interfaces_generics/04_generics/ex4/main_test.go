package main

import (
	"fmt"
	"testing"
)

type centavos int

func TestGenericas(t *testing.T) {
	g := Agrupar([]string{"ab", "c", "de"}, func(s string) int { return len(s) })
	if fmt.Sprint(g) != "map[1:[c] 2:[ab de]]" {
		t.Errorf("Agrupar devolveu %v", g)
	}
	if c := Chaves(map[string]bool{"b": true, "a": false}); fmt.Sprint(c) != "[a b]" {
		t.Errorf("Chaves devolveu %v", c)
	}
	if s := SomarPor([]string{"ab", "c"}, func(s string) centavos { return centavos(len(s)) }); s != 3 {
		t.Errorf("SomarPor devolveu %v; o certo e 3", s)
	}
	if s := SomarPor([]int{1, 2}, func(n int) float64 { return float64(n) / 2 }); s != 1.5 {
		t.Errorf("SomarPor devolveu %v; o certo e 1.5", s)
	}
}

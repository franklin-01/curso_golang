package main

import (
	"fmt"
	"testing"
)

func TestFerramentas(t *testing.T) {
	n := []int{1, 2, 3, 4}
	if r := Filtrar(n, func(x int) bool { return x%2 == 0 }); fmt.Sprint(r) != "[2 4]" {
		t.Errorf("Filtrar devolveu %v; o certo e [2 4]", r)
	}
	if r := Mapear(n, func(x int) string { return fmt.Sprint(x, "!") }); fmt.Sprint(r) != "[1! 2! 3! 4!]" {
		t.Errorf("Mapear devolveu %v", r)
	}
	if r := Reduzir(n, "", func(a string, x int) string { return a + fmt.Sprint(x) }); r != "1234" {
		t.Errorf("Reduzir devolveu %q; o certo e \"1234\"", r)
	}
	if r := Reduzir([]int(nil), 7, func(a, x int) int { return 0 }); r != 7 {
		t.Errorf("Reduzir de uma lista vazia devolveu %d; o certo e o inicio, 7", r)
	}
}

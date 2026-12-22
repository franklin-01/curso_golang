package main

import (
	"fmt"
	"testing"
)

func TestListas(t *testing.T) {
	if r := fmt.Sprint(pares(9)); r != "[2 4 6 8]" {
		t.Errorf("pares(9) devolveu %s; o certo e [2 4 6 8]", r)
	}
	if r := pares(1); len(r) != 0 {
		t.Errorf("pares(1) devolveu %v; o certo e uma lista vazia", r)
	}
	s := []int{1, 5}
	dobrar(s)
	if s[0] != 2 || s[1] != 10 {
		t.Errorf("dobrar([1 5]) deixou a lista em %v; o certo e [2 10]", s)
	}
}

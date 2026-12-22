package main

import (
	"fmt"
	"testing"
)

func TestCopias(t *testing.T) {
	s := []int{5, 9, 1, 7}
	if r := fmt.Sprint(inverter(s)); r != "[7 1 9 5]" {
		t.Errorf("inverter([5 9 1 7]) devolveu %s; o certo e [7 1 9 5]", r)
	}
	if r := fmt.Sprint(ordenar(s)); r != "[1 5 7 9]" {
		t.Errorf("ordenar([5 9 1 7]) devolveu %s; o certo e [1 5 7 9]", r)
	}
	if fmt.Sprint(s) != "[5 9 1 7]" {
		t.Errorf("a lista original mudou para %v", s)
	}
}

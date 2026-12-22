package main

import "testing"

func TestSoma(t *testing.T) {
	if r := soma([]int{1, 2, 3}); r != 6 {
		t.Errorf("soma([1 2 3]) devolveu %d; o certo e 6", r)
	}
	if r := soma(nil); r != 0 {
		t.Errorf("a soma de uma lista vazia devolveu %d; o certo e 0", r)
	}
}

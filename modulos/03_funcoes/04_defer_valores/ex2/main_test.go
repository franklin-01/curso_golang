package main

import "testing"

func TestDuasVezes(t *testing.T) {
	if r := duasVezes(3, dobro); r != 12 {
		t.Errorf("duasVezes(3, dobro) devolveu %d; o certo e 12", r)
	}
	if r := duasVezes(10, func(n int) int { return n - 1 }); r != 8 {
		t.Errorf("duasVezes(10, menos um) devolveu %d; o certo e 8", r)
	}
}

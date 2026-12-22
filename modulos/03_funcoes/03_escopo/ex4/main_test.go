package main

import "testing"

func TestPontuar(t *testing.T) {
	if p, r := pontuar(10, 50, 5); p != 15 || r != 50 {
		t.Errorf("pontuar(10, 50, 5) devolveu %d e %d; o certo e 15 e 50", p, r)
	}
	if p, r := pontuar(48, 50, 5); p != 53 || r != 53 {
		t.Errorf("pontuar(48, 50, 5) devolveu %d e %d; o certo e 53 e 53", p, r)
	}
}

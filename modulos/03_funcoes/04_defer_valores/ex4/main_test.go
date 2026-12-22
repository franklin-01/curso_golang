package main

import "testing"

func TestSomarSe(t *testing.T) {
	if r := somarSe(10, ehPar); r != 30 {
		t.Errorf("somarSe(10, ehPar) devolveu %d; o certo e 30", r)
	}
	if r := somarSe(20, multiploDe(5)); r != 50 {
		t.Errorf("somarSe(20, multiploDe(5)) devolveu %d; o certo e 50", r)
	}
	if multiploDe(4)(6) || !multiploDe(4)(8) {
		t.Errorf("multiploDe(4) deve aceitar 8 e recusar 6")
	}
}

package main

import "testing"

func TestMaior(t *testing.T) {
	if r := maior(3, 8); r != 8 {
		t.Errorf("maior(3, 8) devolveu %d; o certo e 8", r)
	}
	if r := maior(8, 3); r != 8 {
		t.Errorf("maior(8, 3) devolveu %d; o certo e 8", r)
	}
	for _, c := range [][3]int{{9, 1, 2}, {1, 9, 2}, {1, 2, 9}, {9, 9, 9}} {
		if r := maiorDeTres(c[0], c[1], c[2]); r != 9 {
			t.Errorf("maiorDeTres(%d, %d, %d) devolveu %d; o certo e 9", c[0], c[1], c[2], r)
		}
	}
	if r := maiorDeTres(-5, -2, -9); r != -2 {
		t.Errorf("maiorDeTres(-5, -2, -9) devolveu %d; o certo e -2", r)
	}
}

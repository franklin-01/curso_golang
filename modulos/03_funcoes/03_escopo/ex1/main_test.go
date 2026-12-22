package main

import "testing"

func TestSomaAte(t *testing.T) {
	for _, c := range [][2]int{{4, 10}, {1, 1}, {0, 0}, {100, 5050}} {
		if r := somaAte(c[0]); r != c[1] {
			t.Errorf("somaAte(%d) devolveu %d; o certo e %d", c[0], r, c[1])
		}
	}
}

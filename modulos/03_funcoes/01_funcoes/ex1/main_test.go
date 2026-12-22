package main

import "testing"

func TestDobro(t *testing.T) {
	for _, c := range [][2]int{{7, 14}, {0, 0}, {-3, -6}} {
		if r := dobro(c[0]); r != c[1] {
			t.Errorf("dobro(%d) devolveu %d; o certo e %d", c[0], r, c[1])
		}
	}
}

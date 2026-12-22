package main

import "testing"

func TestDividir(t *testing.T) {
	for _, c := range [][4]int{{17, 5, 3, 2}, {10, 2, 5, 0}, {3, 7, 0, 3}} {
		if q, r := dividir(c[0], c[1]); q != c[2] || r != c[3] {
			t.Errorf("dividir(%d, %d) devolveu %d e %d; o certo e %d e %d", c[0], c[1], q, r, c[2], c[3])
		}
	}
}

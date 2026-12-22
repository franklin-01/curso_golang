package main

import "testing"

func TestExtremos(t *testing.T) {
	for _, c := range [][5]int{{8, 3, 5, 3, 8}, {1, 2, 3, 1, 3}, {-1, -5, -3, -5, -1}, {4, 4, 4, 4, 4}} {
		if menor, maior := extremos(c[0], c[1], c[2]); menor != c[3] || maior != c[4] {
			t.Errorf("extremos(%d, %d, %d) devolveu %d e %d; o certo e %d e %d", c[0], c[1], c[2], menor, maior, c[3], c[4])
		}
	}
}

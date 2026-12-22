package main

import "testing"

func TestRaizes(t *testing.T) {
	casos := []struct {
		a, b, c, x1, x2 float64
		q               int
	}{
		{1, -5, 6, 2, 3, 2},
		{-1, 5, -6, 2, 3, 2},
		{1, -2, 1, 1, 1, 1},
		{1, 0, 1, 0, 0, 0},
		{0, 2, 1, 0, 0, -1},
	}
	for _, k := range casos {
		x1, x2, q := raizes(k.a, k.b, k.c)
		if q != k.q {
			t.Errorf("raizes(%v, %v, %v): quantidade %d; o certo e %d", k.a, k.b, k.c, q, k.q)
		}
		if q > 0 && (x1 != k.x1 || x2 != k.x2) {
			t.Errorf("raizes(%v, %v, %v) devolveu %v e %v; o certo e %v e %v", k.a, k.b, k.c, x1, x2, k.x1, k.x2)
		}
	}
}

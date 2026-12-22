package main

import "testing"

func TestEhPrimo(t *testing.T) {
	for _, n := range []int{2, 3, 5, 7, 11, 97} {
		if !ehPrimo(n) {
			t.Errorf("ehPrimo(%d) devolveu false; o certo e true", n)
		}
	}
	for _, n := range []int{-7, 0, 1, 4, 9, 25, 91} {
		if ehPrimo(n) {
			t.Errorf("ehPrimo(%d) devolveu true; o certo e false", n)
		}
	}
}

func TestContarPrimos(t *testing.T) {
	for _, c := range [][2]int{{1, 0}, {2, 1}, {10, 4}, {100, 25}} {
		if r := contarPrimos(c[0]); r != c[1] {
			t.Errorf("contarPrimos(%d) devolveu %d; o certo e %d", c[0], r, c[1])
		}
	}
}

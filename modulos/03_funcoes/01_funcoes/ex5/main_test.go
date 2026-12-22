package main

import (
	"math"
	"testing"
)

func perto(a, b float64) bool { return math.Abs(a-b) < 0.001 }

func TestFolha(t *testing.T) {
	if r := salarioBruto(100, 10); !perto(r, 1000) {
		t.Errorf("salarioBruto(100, 10) devolveu %v; o certo e 1000", r)
	}
	if r := salarioBruto(160, 10); !perto(r, 1600) {
		t.Errorf("salarioBruto(160, 10) devolveu %v; o certo e 1600", r)
	}
	if r := salarioBruto(170, 20); !perto(r, 3500) {
		t.Errorf("salarioBruto(170, 20) devolveu %v; o certo e 3500", r)
	}
	for _, c := range [][2]float64{{2000, 0}, {2001, 200.1}, {4000, 400}, {5000, 1000}} {
		if r := desconto(c[0]); !perto(r, c[1]) {
			t.Errorf("desconto(%v) devolveu %v; o certo e %v", c[0], r, c[1])
		}
	}
	if r := liquido(170, 20); !perto(r, 3150) {
		t.Errorf("liquido(170, 20) devolveu %v; o certo e 3150", r)
	}
}

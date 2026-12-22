package main

import "testing"

func TestRetangulo(t *testing.T) {
	r := Retangulo{Largura: 2, Altura: 5}
	if a := r.Area(); a != 10 {
		t.Errorf("Area() de 2 por 5 devolveu %v; o certo e 10", a)
	}
	if p := r.Perimetro(); p != 14 {
		t.Errorf("Perimetro() de 2 por 5 devolveu %v; o certo e 14", p)
	}
}

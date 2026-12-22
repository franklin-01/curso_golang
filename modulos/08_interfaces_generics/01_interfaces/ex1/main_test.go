package main

import "testing"

type falsa struct{ area float64 }

func (f falsa) Nome() string  { return "falsa" }
func (f falsa) Area() float64 { return f.area }

func TestSomarAreas(t *testing.T) {
	if r := somarAreas([]Forma{falsa{1}, falsa{2.5}, Triangulo{Base: 1, Altura: 3}}); r != 5 {
		t.Errorf("a soma deu %v; o certo e 5 (use so os metodos da interface)", r)
	}
	if r := somarAreas(nil); r != 0 {
		t.Errorf("a soma de nenhuma forma deu %v; o certo e 0", r)
	}
}

package main

import "testing"

func TestVeiculos(t *testing.T) {
	c := Caminhao{Veiculo: Veiculo{Marca: "X"}, Carga: 5}
	c.Acelerar(30)
	c.Acelerar(20)
	if c.Velocidade != 50 {
		t.Errorf("a velocidade do caminhao e %d; o certo e 50", c.Velocidade)
	}
	if r := c.Descrever(); r != "X a 50 km/h com 5 toneladas" {
		t.Errorf("o caminhao se descreve como %q", r)
	}
	if r := c.Veiculo.Descrever(); r != "X a 50 km/h" {
		t.Errorf("o veiculo se descreve como %q", r)
	}
}

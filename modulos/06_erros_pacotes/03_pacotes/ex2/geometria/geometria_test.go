package geometria

import (
	"math"
	"testing"
)

func TestAreas(t *testing.T) {
	if r := (Retangulo{Largura: 2, Altura: 5}).Area(); r != 10 {
		t.Errorf("a area do retangulo de 2 por 5 deu %v; o certo e 10", r)
	}
	if r := (Circulo{Raio: 2}).Area(); math.Abs(r-12.566) > 0.001 {
		t.Errorf("a area do circulo de raio 2 deu %v; o certo e 12.566...", r)
	}
}

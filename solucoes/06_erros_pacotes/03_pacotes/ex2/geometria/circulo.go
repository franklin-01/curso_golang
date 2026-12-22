package geometria

import "math"

// Circulo e uma forma redonda.
type Circulo struct {
	Raio float64
}

// Area devolve a area do circulo.
func (c Circulo) Area() float64 {
	return math.Pi * c.Raio * c.Raio
}

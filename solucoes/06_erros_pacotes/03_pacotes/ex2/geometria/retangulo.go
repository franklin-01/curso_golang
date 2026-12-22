// Package geometria calcula areas.
package geometria

// Retangulo e uma forma com quatro lados.
type Retangulo struct {
	Largura, Altura float64
}

// Area devolve a area do retangulo.
func (r Retangulo) Area() float64 {
	return r.Largura * r.Altura
}

package main

import "fmt"

type Retangulo struct {
	Largura, Altura float64
}

func (r Retangulo) Area() float64 {
	return r.Largura * r.Altura
}

func (r Retangulo) Perimetro() float64 {
	return 2 * (r.Largura + r.Altura)
}

func main() {
	sala := Retangulo{Largura: 3, Altura: 4}
	fmt.Println("Area:", sala.Area())
	fmt.Println("Perimetro:", sala.Perimetro())
}

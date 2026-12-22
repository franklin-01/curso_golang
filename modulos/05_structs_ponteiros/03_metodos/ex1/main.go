package main

import "fmt"

type Retangulo struct {
	Largura, Altura float64
}

// Transforme em um metodo.
func area(r Retangulo) float64 {
	return r.Largura * r.Altura
}

func main() {
	sala := Retangulo{Largura: 3, Altura: 4}
	fmt.Println("Area:", area(sala))
}

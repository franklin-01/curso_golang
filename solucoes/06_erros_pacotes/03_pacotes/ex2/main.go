package main

import (
	"fmt"

	"formas/geometria"
)

func main() {
	sala := geometria.Retangulo{Largura: 3, Altura: 4}
	mesa := geometria.Circulo{Raio: 1}
	fmt.Printf("Retangulo: %.2f\n", sala.Area())
	fmt.Printf("Circulo: %.2f\n", mesa.Area())
}

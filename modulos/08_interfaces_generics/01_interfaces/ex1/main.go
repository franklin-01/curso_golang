package main

import "fmt"

type Forma interface {
	Nome() string
	Area() float64
}

type Quadrado struct{ Lado float64 }

func (q Quadrado) Nome() string  { return "Quadrado" }
func (q Quadrado) Area() float64 { return q.Lado * q.Lado }

// Crie aqui o Triangulo e a funcao somarAreas.

func main() {
	formas := []Forma{Quadrado{Lado: 3}, Triangulo{Base: 4, Altura: 5}}
	for _, f := range formas {
		fmt.Printf("%s: %.2f\n", f.Nome(), f.Area())
	}
	fmt.Printf("Soma: %.2f\n", somarAreas(formas))
}

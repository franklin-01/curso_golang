package main

import "fmt"

type Forma interface {
	Nome() string
	Area() float64
}

type Quadrado struct{ Lado float64 }

func (q Quadrado) Nome() string  { return "Quadrado" }
func (q Quadrado) Area() float64 { return q.Lado * q.Lado }

type Triangulo struct{ Base, Altura float64 }

func (t Triangulo) Nome() string  { return "Triangulo" }
func (t Triangulo) Area() float64 { return t.Base * t.Altura / 2 }

func somarAreas(formas []Forma) float64 {
	soma := 0.0
	for _, f := range formas {
		soma += f.Area()
	}
	return soma
}

func main() {
	formas := []Forma{Quadrado{Lado: 3}, Triangulo{Base: 4, Altura: 5}}
	for _, f := range formas {
		fmt.Printf("%s: %.2f\n", f.Nome(), f.Area())
	}
	fmt.Printf("Soma: %.2f\n", somarAreas(formas))
}

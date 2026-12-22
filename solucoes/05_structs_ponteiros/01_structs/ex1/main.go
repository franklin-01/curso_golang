package main

import "fmt"

type Pet struct {
	Nome  string
	Idade int
	Peso  float64
}

func main() {
	p := Pet{Nome: "Rex", Idade: 4, Peso: 12.5}
	p.Idade = 5
	fmt.Println("Nome:", p.Nome)
	fmt.Println("Idade:", p.Idade)
	fmt.Println("Peso:", p.Peso)
}

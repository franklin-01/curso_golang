package main

import "fmt"

func main() {
	// Troque cada TIPO pelo tipo correto.
	var nome TIPO = "Rex"
	var idade TIPO = 4
	var peso TIPO = 12.5
	var vacinado TIPO = true

	fmt.Println("Nome:", nome)
	fmt.Println("Idade:", idade)
	fmt.Println("Peso:", peso)
	fmt.Println("Vacinado:", vacinado)
}

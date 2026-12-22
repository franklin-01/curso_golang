package main

import "fmt"

func main() {
	// Pessoa 1: adulta, com ingresso.
	idade := 20
	temIngresso := true
	convidado := false
	entra := (idade >= 18 && temIngresso) || convidado
	fmt.Println("Pessoa 1 entra:", entra)

	// Pessoa 2: menor, com ingresso.
	idade = 16
	entra = (idade >= 18 && temIngresso) || convidado
	fmt.Println("Pessoa 2 entra:", entra)

	// Pessoa 3: menor, sem ingresso, convidada.
	temIngresso = false
	convidado = true
	entra = (idade >= 18 && temIngresso) || convidado
	fmt.Println("Pessoa 3 entra:", entra)
}

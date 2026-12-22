package main

import "fmt"

func main() {
	precos := map[string]float64{
		"cafe": 15.5,
		"pao":  8,
	}

	// Acrescente o bolo e mude o preco do pao aqui.

	fmt.Println("Bolo:", 0)
	fmt.Println("Pao:", precos["pao"])
	fmt.Println("Produtos:", len(precos))
}

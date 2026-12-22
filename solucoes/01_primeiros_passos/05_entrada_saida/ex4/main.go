package main

import "fmt"

func main() {
	// entrada
	var peso, altura float64
	fmt.Print("Peso: ")
	fmt.Scan(&peso)
	fmt.Print("Altura: ")
	fmt.Scan(&altura)

	// processamento
	imc := peso / (altura * altura)
	dentro := imc >= 18.5 && imc < 25

	// saida
	fmt.Printf("IMC: %.2f\n", imc)
	fmt.Printf("Dentro da faixa: %t\n", dentro)
}

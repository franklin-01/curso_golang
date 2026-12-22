package main

import "fmt"

func creditar(valor float64) {
	saldo = saldo + valor
}

func debitar(valor float64) {
	if valor > saldo {
		ok = false
	} else {
		saldo = saldo - valor
		ok = true
	}
}

func main() {
	saldo := 100.0

	creditar(50)
	fmt.Printf("Depois do credito: %.2f\n", saldo)

	debitar(120)
	fmt.Printf("Depois do debito: %.2f\n", saldo)

	debitar(500)
	if !ok {
		fmt.Println("Saldo insuficiente")
	}
	fmt.Printf("Saldo final: %.2f\n", saldo)
}

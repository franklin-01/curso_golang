package main

import "fmt"

func creditar(saldo, valor float64) float64 {
	return saldo + valor
}

func debitar(saldo, valor float64) (float64, bool) {
	if valor > saldo {
		return saldo, false
	}
	return saldo - valor, true
}

func main() {
	saldo := 100.0

	saldo = creditar(saldo, 50)
	fmt.Printf("Depois do credito: %.2f\n", saldo)

	saldo, ok := debitar(saldo, 120)
	fmt.Printf("Depois do debito: %.2f\n", saldo)

	saldo, ok = debitar(saldo, 500)
	if !ok {
		fmt.Println("Saldo insuficiente")
	}
	fmt.Printf("Saldo final: %.2f\n", saldo)
}

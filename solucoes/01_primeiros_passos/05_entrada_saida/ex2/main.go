package main

import "fmt"

func main() {
	var compra, pago float64

	fmt.Print("Valor da compra: ")
	fmt.Scan(&compra)
	fmt.Print("Valor pago: ")
	fmt.Scan(&pago)

	fmt.Printf("Troco: R$ %.2f\n", pago-compra)
}

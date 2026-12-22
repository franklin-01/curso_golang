package main

import "fmt"

const taxaEntrega = 5.0
const percentualDesconto = 10.0

func comEntrega(valor float64) float64 {
	return valor + taxaEntrega
}

func comDesconto(valor float64) float64 {
	return valor - valor*percentualDesconto/100
}

func main() {
	valor := comDesconto(200)
	fmt.Printf("Com desconto: %.2f\n", valor)
	valor = comEntrega(valor)
	fmt.Printf("Com entrega: %.2f\n", valor)
}

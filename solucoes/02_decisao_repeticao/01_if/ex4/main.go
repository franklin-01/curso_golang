package main

import "fmt"

func main() {
	const valorFrete = 15.0
	var preco float64
	var quantidade int

	fmt.Print("Preco: ")
	fmt.Scan(&preco)
	fmt.Print("Quantidade: ")
	fmt.Scan(&quantidade)

	subtotal := preco * float64(quantidade)

	desconto := 0.0
	if subtotal >= 200 {
		desconto = subtotal * 0.10
	} else if subtotal >= 100 {
		desconto = subtotal * 0.05
	}

	frete := valorFrete
	if subtotal-desconto >= 150 {
		frete = 0
	}

	fmt.Printf("Subtotal: R$ %.2f\n", subtotal)
	fmt.Printf("Desconto: R$ %.2f\n", desconto)
	fmt.Printf("Frete: R$ %.2f\n", frete)
	fmt.Printf("Total: R$ %.2f\n", subtotal-desconto+frete)
}

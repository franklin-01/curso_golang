package main

import "fmt"

func main() {
	const entrega = 5.90
	var produto string
	var quantidade int
	var preco float64

	fmt.Print("Produto: ")
	fmt.Scan(&produto)
	fmt.Print("Quantidade: ")
	fmt.Scan(&quantidade)
	fmt.Print("Preco: ")
	fmt.Scan(&preco)

	subtotal := float64(quantidade) * preco

	fmt.Printf("%d x %s\n", quantidade, produto)
	fmt.Printf("Subtotal: R$ %.2f\n", subtotal)
	fmt.Printf("Entrega: R$ %.2f\n", entrega)
	fmt.Printf("Total: R$ %.2f\n", subtotal+entrega)
	fmt.Printf("Compra acima de R$ 50: %t\n", subtotal > 50)
}

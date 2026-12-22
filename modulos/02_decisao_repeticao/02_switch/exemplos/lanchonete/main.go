package main

import "fmt"

func main() {
	var codigo, quantidade int
	fmt.Println("1 - Cafe   2 - Suco   3 - Agua")
	fmt.Print("Codigo: ")
	fmt.Scan(&codigo)
	fmt.Print("Quantidade: ")
	fmt.Scan(&quantidade)

	preco := 0.0
	switch codigo {
	case 1:
		preco = 5.0
	case 2, 3:
		preco = 4.0
	default:
		fmt.Println("Codigo invalido")
	}

	desconto := 0
	switch {
	case quantidade >= 10:
		desconto = 20
	case quantidade >= 5:
		desconto = 10
	}

	total := preco * float64(quantidade)
	total -= total * float64(desconto) / 100
	fmt.Printf("Desconto: %d%%\n", desconto)
	fmt.Printf("Total: R$ %.2f\n", total)
}

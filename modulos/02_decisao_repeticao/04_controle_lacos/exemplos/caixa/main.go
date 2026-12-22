package main

import "fmt"

func main() {
	total := 0.0
	itens := 0

	for {
		var preco float64
		fmt.Print("Preco (0 encerra): ")
		fmt.Scan(&preco)
		if preco == 0 {
			break
		}
		if preco < 0 {
			fmt.Println("Preco invalido")
			continue
		}
		total += preco
		itens++
	}
	fmt.Printf("%d itens, total R$ %.2f\n", itens, total)

	// Uma barra com uma estrela para cada item.
	for linha := 1; linha <= 2; linha++ {
		for range itens {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

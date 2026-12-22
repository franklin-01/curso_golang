package main

import "fmt"

func main() {
	total := 0.0
	itens := 0

	for {
		var preco float64
		var quantidade int
		fmt.Print("Preco: ")
		fmt.Scan(&preco)
		if preco == 0 {
			break
		}
		fmt.Print("Quantidade: ")
		fmt.Scan(&quantidade)
		if quantidade < 1 {
			fmt.Println("Item ignorado")
			continue
		}
		total += preco * float64(quantidade)
		itens += quantidade
	}

	if total >= 500 {
		total = total * 0.80
	} else if total >= 100 {
		total = total * 0.90
	}

	if itens == 0 {
		fmt.Println("Nenhum item")
	} else {
		media := total / float64(itens)
		fmt.Println("Itens:", itens)
		fmt.Printf("Total: R$ %.2f\n", total)
		fmt.Printf("Media por item: R$ %.2f\n", media)
	}
}

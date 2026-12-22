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
		switch preco {
		case 0:
			break
		}
		fmt.Print("Quantidade: ")
		fmt.Scan(&quantidade)
		if quantidade < 1 {
			fmt.Println("Item ignorado")
		}
		total += preco * quantidade
		itens += quantidade
	}

	if total >= 100 {
		total = total * 0.90
	} else if total >= 500 {
		total = total * 0.80
	}

	media := total / itens
	fmt.Println("Itens:", itens)
	fmt.Printf("Total: R$ %.2f\n", total)
	fmt.Printf("Media por item: R$ %.2f\n", media)
}

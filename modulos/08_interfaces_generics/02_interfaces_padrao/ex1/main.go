package main

import "fmt"

type Item struct {
	Nome       string
	Quantidade int
	Preco      int
}

func recibo(itens []Item) {
	total := 0
	for _, i := range itens {
		subtotal := i.Quantidade * i.Preco
		fmt.Printf("%s: %d x %d = %d\n", i.Nome, i.Quantidade, i.Preco, subtotal)
		total += subtotal
	}
	fmt.Println("Total:", total)
}

func main() {
	recibo([]Item{{"cafe", 2, 15}, {"pao", 1, 8}})
}

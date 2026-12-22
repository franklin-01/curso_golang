package main

import "fmt"

type Dinheiro int

func (d Dinheiro) String() string {
	sinal := ""
	if d < 0 {
		sinal = "-"
		d = -d
	}
	return fmt.Sprintf("%sR$ %d,%02d", sinal, int(d/100), int(d%100))
}

func (d Dinheiro) Vezes(n int) Dinheiro {
	return d * Dinheiro(n)
}

type Item struct {
	Nome       string
	Preco      Dinheiro
	Quantidade int
}

func (i Item) Subtotal() Dinheiro {
	return i.Preco.Vezes(i.Quantidade)
}

func main() {
	itens := []Item{
		{Nome: "caneta", Preco: 250, Quantidade: 3},
		{Nome: "caderno", Preco: 1205, Quantidade: 2},
	}
	var total Dinheiro
	for _, item := range itens {
		fmt.Printf("%s: %s\n", item.Nome, item.Subtotal())
		total += item.Subtotal()
	}
	fmt.Println("Total:", total)
}

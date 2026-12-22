package main

import "fmt"

type Item struct {
	Nome       string
	Preco      float64
	Quantidade int
}

func (i Item) Subtotal() float64 {
	return i.Preco * float64(i.Quantidade)
}

type Pedido struct {
	Cliente string
	Itens   []Item
}

func (p *Pedido) Adicionar(i Item) {
	p.Itens = append(p.Itens, i)
}

func (p Pedido) Total() float64 {
	total := 0.0
	for _, i := range p.Itens {
		total += i.Subtotal()
	}
	return total
}

type PedidoExpresso struct {
	Pedido
	Taxa float64
}

func (p PedidoExpresso) Total() float64 {
	return p.Pedido.Total() + p.Taxa
}

func main() {
	p := PedidoExpresso{Pedido: Pedido{Cliente: "Ana"}, Taxa: 12}
	p.Adicionar(Item{Nome: "Cafe", Preco: 15, Quantidade: 2})
	p.Adicionar(Item{Nome: "Pao", Preco: 8, Quantidade: 1})

	fmt.Println("Cliente:", p.Cliente)
	fmt.Println("Sem a taxa:", p.Pedido.Total())
	fmt.Println("Com a taxa:", p.Total())
}

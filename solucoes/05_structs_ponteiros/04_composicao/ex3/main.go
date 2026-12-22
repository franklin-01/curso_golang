package main

import "fmt"

type Item struct {
	Produto    string
	Preco      int
	Quantidade int
}

func (i Item) Subtotal() int {
	return i.Preco * i.Quantidade
}

type Cupom struct {
	Codigo     string
	Percentual int
}

type Pedido struct {
	Cliente string
	Itens   []Item
	Cupom   *Cupom
}

func (p *Pedido) Adicionar(novo Item) {
	for i := range p.Itens {
		if p.Itens[i].Produto == novo.Produto {
			p.Itens[i].Quantidade += novo.Quantidade
			return
		}
	}
	p.Itens = append(p.Itens, novo)
}

func (p *Pedido) Total() int {
	total := 0
	for _, i := range p.Itens {
		total += i.Subtotal()
	}
	if p.Cupom != nil {
		total -= total * p.Cupom.Percentual / 100
	}
	return total
}

func main() {
	p := Pedido{Cliente: "Ana"}
	p.Adicionar(Item{Produto: "cafe", Preco: 1500, Quantidade: 2})
	p.Adicionar(Item{Produto: "pao", Preco: 800, Quantidade: 1})
	p.Adicionar(Item{Produto: "cafe", Preco: 1500, Quantidade: 1})
	fmt.Println("Itens:", len(p.Itens))
	fmt.Println("Total:", p.Total())

	p.Cupom = &Cupom{Codigo: "GO10", Percentual: 10}
	fmt.Printf("Com o cupom %s: %d\n", p.Cupom.Codigo, p.Total())
}

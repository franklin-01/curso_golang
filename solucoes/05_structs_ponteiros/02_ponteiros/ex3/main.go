package main

import "fmt"

type Produto struct {
	Nome     string
	Preco    float64
	Promocao bool
}

func aplicarDesconto(p *Produto, percentual float64) bool {
	if percentual <= 0 || percentual > 90 {
		return false
	}
	p.Preco -= p.Preco * percentual / 100
	p.Promocao = true
	return true
}

func maisCaro(produtos []Produto) *Produto {
	var maior *Produto
	for i := range produtos {
		if maior == nil || produtos[i].Preco > maior.Preco {
			maior = &produtos[i]
		}
	}
	return maior
}

func main() {
	produtos := []Produto{
		{Nome: "caneta", Preco: 2},
		{Nome: "mochila", Preco: 120},
		{Nome: "caderno", Preco: 15},
	}
	caro := maisCaro(produtos)
	aplicarDesconto(caro, 25)
	if !aplicarDesconto(caro, 95) {
		fmt.Println("Desconto recusado")
	}
	for _, p := range produtos {
		fmt.Printf("%s %.2f %v\n", p.Nome, p.Preco, p.Promocao)
	}
}

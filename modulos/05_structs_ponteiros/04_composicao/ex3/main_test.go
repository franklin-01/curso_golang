package main

import "testing"

func TestPedido(t *testing.T) {
	var p Pedido
	if p.Total() != 0 {
		t.Errorf("um pedido vazio custa %d; o certo e 0", p.Total())
	}
	p.Adicionar(Item{Produto: "a", Preco: 100, Quantidade: 1})
	p.Adicionar(Item{Produto: "b", Preco: 50, Quantidade: 2})
	p.Adicionar(Item{Produto: "a", Preco: 100, Quantidade: 3})
	if len(p.Itens) != 2 || p.Itens[0].Quantidade != 4 {
		t.Errorf("os itens ficaram assim: %+v", p.Itens)
	}
	if r := p.Total(); r != 500 {
		t.Errorf("Total() devolveu %d; o certo e 500", r)
	}
	p.Cupom = &Cupom{Codigo: "X", Percentual: 20}
	if r := p.Total(); r != 400 {
		t.Errorf("Total() com 20%% de desconto devolveu %d; o certo e 400", r)
	}
}

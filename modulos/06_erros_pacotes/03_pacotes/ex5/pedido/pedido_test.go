package pedido_test

import (
	"errors"
	"testing"

	"lanchonete/cardapio"
	"lanchonete/pedido"
)

func TestPedido(t *testing.T) {
	p := pedido.Novo()
	if err := p.Adicionar("cafe", 1); err != nil {
		t.Errorf("Adicionar(cafe, 1) devolveu %v", err)
	}
	p.Adicionar("bolo", 2)
	p.Adicionar("cafe", 2)
	itens := p.Itens()
	if len(itens) != 2 || itens[0] != (pedido.Item{Produto: "cafe", Quantidade: 3, Subtotal: 1350}) {
		t.Errorf("Itens() devolveu %+v", itens)
	}
	if p.Total() != 3200 {
		t.Errorf("Total() devolveu %d; o certo e 3200", p.Total())
	}
	err := p.Adicionar("pizza", 1)
	if !errors.Is(err, cardapio.ErrProduto) || err.Error() != "pizza: produto desconhecido" {
		t.Errorf("Adicionar(pizza) devolveu %v", err)
	}
	if err := p.Adicionar("cafe", 0); err == nil || err.Error() != "quantidade invalida" {
		t.Errorf("Adicionar(cafe, 0) devolveu %v", err)
	}
	if p.Total() != 3200 {
		t.Errorf("um erro mudou o total para %d", p.Total())
	}
}

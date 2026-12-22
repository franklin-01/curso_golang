// Package pedido monta o pedido de um cliente.
package pedido

import (
	"errors"
	"fmt"

	"lanchonete/cardapio"
)

// Item e uma linha do pedido. O subtotal esta em centavos.
type Item struct {
	Produto    string
	Quantidade int
	Subtotal   int
}

// Pedido junta os itens de um cliente. Crie com Novo.
type Pedido struct {
	itens []Item
}

// Novo cria um pedido vazio.
func Novo() *Pedido {
	return &Pedido{}
}

// Adicionar inclui n unidades de um produto.
func (p *Pedido) Adicionar(produto string, n int) error {
	if n < 1 {
		return errors.New("quantidade invalida")
	}
	preco, err := cardapio.Preco(produto)
	if err != nil {
		return fmt.Errorf("%s: %w", produto, err)
	}
	for i := range p.itens {
		if p.itens[i].Produto == produto {
			p.itens[i].Quantidade += n
			p.itens[i].Subtotal += n * preco
			return nil
		}
	}
	p.itens = append(p.itens, Item{Produto: produto, Quantidade: n, Subtotal: n * preco})
	return nil
}

// Itens devolve uma copia dos itens, na ordem de inclusao.
func (p *Pedido) Itens() []Item {
	return append([]Item(nil), p.itens...)
}

// Total devolve a soma dos subtotais, em centavos.
func (p *Pedido) Total() int {
	total := 0
	for _, i := range p.itens {
		total += i.Subtotal
	}
	return total
}

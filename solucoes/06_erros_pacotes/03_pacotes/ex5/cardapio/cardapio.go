// Package cardapio informa os produtos e os precos da lanchonete.
package cardapio

import (
	"errors"
	"slices"
)

// ErrProduto indica um produto que nao esta no cardapio.
var ErrProduto = errors.New("produto desconhecido")

func tabela() map[string]int {
	return map[string]int{"suco": 700, "cafe": 450, "bolo": 925}
}

// Preco devolve o preco de um produto, em centavos.
func Preco(produto string) (int, error) {
	preco, ok := tabela()[produto]
	if !ok {
		return 0, ErrProduto
	}
	return preco, nil
}

// Produtos devolve os nomes em ordem alfabetica.
func Produtos() []string {
	var nomes []string
	for nome := range tabela() {
		nomes = append(nomes, nome)
	}
	slices.Sort(nomes)
	return nomes
}

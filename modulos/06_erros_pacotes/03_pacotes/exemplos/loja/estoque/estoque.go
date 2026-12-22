// Package estoque controla a quantidade de cada produto.
package estoque

import "errors"

// ErrFalta indica que nao ha quantidade suficiente.
var ErrFalta = errors.New("quantidade insuficiente")

// Estoque guarda as quantidades. Crie com Novo.
type Estoque struct {
	itens map[string]int
}

// Novo cria um estoque vazio.
func Novo() *Estoque {
	return &Estoque{itens: make(map[string]int)}
}

// Entrar soma unidades de um produto.
func (e *Estoque) Entrar(produto string, n int) {
	e.itens[produto] += n
}

// Sair tira unidades de um produto.
func (e *Estoque) Sair(produto string, n int) error {
	if n > e.itens[produto] {
		return ErrFalta
	}
	e.itens[produto] -= n
	return nil
}

// Quantidade diz quantas unidades ha de um produto.
func (e *Estoque) Quantidade(produto string) int {
	return e.itens[produto]
}

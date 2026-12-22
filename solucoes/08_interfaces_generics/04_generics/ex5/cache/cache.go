// Package cache guarda valores com um limite de quantidade.
package cache

import "container/list"

type par[K comparable, V any] struct {
	chave K
	valor V
}

// Cache descarta o item usado ha mais tempo quando enche. Crie com Novo.
type Cache[K comparable, V any] struct {
	limite      int
	ordem       *list.List // o mais recente fica na frente
	itens       map[K]*list.Element
	aoDescartar func(K, V)
}

// Novo cria um cache vazio. Um limite menor que 1 vale 1.
func Novo[K comparable, V any](limite int) *Cache[K, V] {
	return &Cache[K, V]{limite: max(limite, 1), ordem: list.New(), itens: make(map[K]*list.Element)}
}

// AoDescartar registra uma funcao chamada a cada descarte.
func (c *Cache[K, V]) AoDescartar(f func(K, V)) { c.aoDescartar = f }

// Tamanho diz quantos itens ha.
func (c *Cache[K, V]) Tamanho() int { return len(c.itens) }

// Pegar devolve o valor e marca a chave como usada.
func (c *Cache[K, V]) Pegar(chave K) (V, bool) {
	e, ok := c.itens[chave]
	if !ok {
		var zero V
		return zero, false
	}
	c.ordem.MoveToFront(e)
	return e.Value.(*par[K, V]).valor, true
}

// Guardar inclui ou troca um valor.
func (c *Cache[K, V]) Guardar(chave K, valor V) {
	if e, ok := c.itens[chave]; ok {
		e.Value.(*par[K, V]).valor = valor
		c.ordem.MoveToFront(e)
		return
	}
	if len(c.itens) >= c.limite {
		c.descartar()
	}
	c.itens[chave] = c.ordem.PushFront(&par[K, V]{chave, valor})
}

func (c *Cache[K, V]) descartar() {
	p := c.ordem.Remove(c.ordem.Back()).(*par[K, V])
	delete(c.itens, p.chave)
	if c.aoDescartar != nil {
		c.aoDescartar(p.chave, p.valor)
	}
}

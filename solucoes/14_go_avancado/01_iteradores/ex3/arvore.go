// Package arvore tem um mapa que percorre as chaves em ordem.
package arvore

import (
	"cmp"
	"iter"
)

type no[K cmp.Ordered, V any] struct {
	chave    K
	valor    V
	esq, dir *no[K, V]
}

// Mapa em ordem de chave. O valor zero esta pronto para usar.
type Mapa[K cmp.Ordered, V any] struct {
	raiz    *no[K, V]
	tamanho int
}

// lugar devolve o endereco do ponteiro em que a chave esta, ou estaria.
func (m *Mapa[K, V]) lugar(chave K) **no[K, V] {
	p := &m.raiz
	for *p != nil && (*p).chave != chave {
		if chave < (*p).chave {
			p = &(*p).esq
		} else {
			p = &(*p).dir
		}
	}
	return p
}

// Por grava ou troca o valor da chave.
func (m *Mapa[K, V]) Por(chave K, valor V) {
	p := m.lugar(chave)
	if *p == nil {
		*p = &no[K, V]{chave: chave}
		m.tamanho++
	}
	(*p).valor = valor
}

// Buscar devolve o valor da chave.
func (m *Mapa[K, V]) Buscar(chave K) (V, bool) {
	if n := *m.lugar(chave); n != nil {
		return n.valor, true
	}
	var zero V
	return zero, false
}

// Tamanho diz quantas chaves existem.
func (m *Mapa[K, V]) Tamanho() int { return m.tamanho }

func (n *no[K, V]) tudo(yield func(K, V) bool) bool {
	return n == nil || n.esq.tudo(yield) && yield(n.chave, n.valor) && n.dir.tudo(yield)
}

// All percorre tudo, em ordem de chave.
func (m *Mapa[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { m.raiz.tudo(yield) }
}

func (n *no[K, V]) intervalo(de, ate K, yield func(K, V) bool) bool {
	if n == nil {
		return true
	}
	if n.chave > de && !n.esq.intervalo(de, ate, yield) {
		return false
	}
	if de <= n.chave && n.chave <= ate && !yield(n.chave, n.valor) {
		return false
	}
	return n.chave >= ate || n.dir.intervalo(de, ate, yield)
}

// Intervalo percorre as chaves de de ate ate, inclusive.
func (m *Mapa[K, V]) Intervalo(de, ate K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { m.raiz.intervalo(de, ate, yield) }
}

package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Conjunto[T comparable] struct {
	itens map[T]struct{}
}

func NovoConjunto[T comparable](itens ...T) *Conjunto[T] {
	c := &Conjunto[T]{itens: make(map[T]struct{})}
	for _, item := range itens {
		c.Adicionar(item)
	}
	return c
}

func (c *Conjunto[T]) Adicionar(item T) bool {
	if c.Contem(item) {
		return false
	}
	c.itens[item] = struct{}{}
	return true
}

func (c *Conjunto[T]) Remover(item T) { delete(c.itens, item) }

func (c *Conjunto[T]) Contem(item T) bool {
	_, ok := c.itens[item]
	return ok
}

func (c *Conjunto[T]) Tamanho() int { return len(c.itens) }

func (c *Conjunto[T]) Uniao(outro *Conjunto[T]) *Conjunto[T] {
	novo := NovoConjunto[T]()
	for item := range c.itens {
		novo.Adicionar(item)
	}
	for item := range outro.itens {
		novo.Adicionar(item)
	}
	return novo
}

func (c *Conjunto[T]) Intersecao(outro *Conjunto[T]) *Conjunto[T] {
	novo := NovoConjunto[T]()
	for item := range c.itens {
		if outro.Contem(item) {
			novo.Adicionar(item)
		}
	}
	return novo
}

func Ordenados[T cmp.Ordered](c *Conjunto[T]) []T {
	lista := make([]T, 0, c.Tamanho())
	for item := range c.itens {
		lista = append(lista, item)
	}
	slices.Sort(lista)
	return lista
}

func main() {
	a := NovoConjunto("ana", "bia", "leo")
	b := NovoConjunto("bia", "rui", "leo")
	fmt.Println("Todos:", Ordenados(a.Uniao(b)))
	fmt.Println("Nas duas:", Ordenados(a.Intersecao(b)))
}

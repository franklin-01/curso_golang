// Package armazem guarda livros com marcadores.
package armazem

import (
	"errors"
	"slices"
	"sync"
)

var ErrNaoExiste = errors.New("livro nao existe")

type Livro struct {
	ID         int
	Titulo     string
	Marcadores []string
}

// Armazem pode ser usado por varias goroutines.
type Armazem interface {
	// Incluir ignora o ID recebido e devolve o livro com um novo, que
	// nunca foi usado antes, nem por um livro apagado.
	Incluir(l Livro) (Livro, error)
	// Mudar troca o titulo e todos os marcadores. ErrNaoExiste.
	Mudar(l Livro) error
	// Apagar remove o livro e os marcadores. ErrNaoExiste.
	Apagar(id int) error
	// Buscar devolve os livros que tem o marcador, em ordem de ID, com
	// todos os marcadores deles. Com "", devolve todos os livros. Os
	// marcadores saem em ordem alfabetica, sem repeticao.
	Buscar(marcador string) ([]Livro, error)
}

// Memoria e um Armazem que nao sobrevive ao fim do programa.
type Memoria struct {
	mu     sync.Mutex
	ultimo int
	livros []Livro
}

func arrumar(marcadores []string) []string {
	m := slices.Clone(marcadores)
	slices.Sort(m)
	return slices.Compact(m)
}

func (m *Memoria) Incluir(l Livro) (Livro, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ultimo++
	l.ID, l.Marcadores = m.ultimo, arrumar(l.Marcadores)
	m.livros = append(m.livros, l)
	l.Marcadores = slices.Clone(l.Marcadores)
	return l, nil
}

func (m *Memoria) indice(id int) int {
	return slices.IndexFunc(m.livros, func(l Livro) bool { return l.ID == id })
}

func (m *Memoria) Mudar(l Livro) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.indice(l.ID)
	if i == -1 {
		return ErrNaoExiste
	}
	l.Marcadores = arrumar(l.Marcadores)
	m.livros[i] = l
	return nil
}

func (m *Memoria) Apagar(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.indice(id)
	if i == -1 {
		return ErrNaoExiste
	}
	m.livros = slices.Delete(m.livros, i, i+1)
	return nil
}

func (m *Memoria) Buscar(marcador string) ([]Livro, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var lista []Livro
	for _, l := range m.livros {
		if marcador == "" || slices.Contains(l.Marcadores, marcador) {
			l.Marcadores = slices.Clone(l.Marcadores)
			lista = append(lista, l)
		}
	}
	return lista, nil
}

// Package multa calcula multas por atraso.
package multa

import "errors"

// ErrBloqueado indica uma pessoa que nao pode mais pegar livros.
var ErrBloqueado = errors.New("pessoa bloqueada")

// Pessoa que pegou um livro.
type Pessoa struct {
	Aluno     bool
	Bloqueada bool
}

const maxima = 50

// Calcular devolve a multa por dias de atraso.
func Calcular(p Pessoa, dias int) (int, error) {
	if p.Bloqueada {
		return 0, ErrBloqueado
	}
	if dias <= 0 {
		return 0, nil
	}
	valor := dias * 2
	if dias > 10 {
		valor += dias - 10
	}
	if p.Aluno {
		valor /= 2
	}
	if valor > maxima {
		valor = maxima
	}
	return valor, nil
}

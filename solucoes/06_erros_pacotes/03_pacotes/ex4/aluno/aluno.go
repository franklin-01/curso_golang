// Package aluno representa os alunos e as suas notas.
package aluno

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Aluno tem um nome e pelo menos uma nota.
type Aluno struct {
	Nome  string
	Notas []float64
}

// Media devolve a media das notas.
func (a Aluno) Media() float64 {
	soma := 0.0
	for _, n := range a.Notas {
		soma += n
	}
	return soma / float64(len(a.Notas))
}

// Ler interpreta uma linha no formato "nome: nota nota".
func Ler(linha string) (Aluno, error) {
	nome, resto, ok := strings.Cut(linha, ":")
	if !ok {
		return Aluno{}, errors.New("formato invalido")
	}
	a := Aluno{Nome: strings.TrimSpace(nome)}
	for _, texto := range strings.Fields(resto) {
		n, err := strconv.ParseFloat(texto, 64)
		if err != nil {
			return Aluno{}, fmt.Errorf("nota invalida: %q", texto)
		}
		a.Notas = append(a.Notas, n)
	}
	if len(a.Notas) == 0 {
		return Aluno{}, errors.New("sem notas")
	}
	return a, nil
}

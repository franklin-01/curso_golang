// Package mural tem as regras de um mural de recados.
package mural

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	autorMaximo = 30
	textoMaximo = 300
)

// ErrNaoExiste indica um recado desconhecido.
var ErrNaoExiste = errors.New("recado nao existe")

// Recado deixado por um visitante.
type Recado struct {
	ID     int       `json:"id"`
	Autor  string    `json:"autor"`
	Texto  string    `json:"texto"`
	Criado time.Time `json:"criado"`
}

// ErroCampo diz qual campo esta errado, e por que.
type ErroCampo struct {
	Campo    string
	Mensagem string
}

func (e *ErroCampo) Error() string { return e.Campo + ": " + e.Mensagem }

// Erros junta os problemas de todos os campos.
type Erros []error

func (e Erros) Error() string { return errors.Join(e...).Error() }

// Unwrap permite usar errors.Is e errors.As com cada um.
func (e Erros) Unwrap() []error { return e }

// PorCampo devolve as mensagens pelo nome do campo.
func (e Erros) PorCampo() map[string]string {
	m := make(map[string]string)
	for _, err := range e {
		var c *ErroCampo
		if errors.As(err, &c) {
			m[c.Campo] = c.Mensagem
		}
	}
	return m
}

func conferir(campo, valor string, maximo int) error {
	if valor == "" {
		return &ErroCampo{campo, "campo obrigatorio"}
	}
	if utf8.RuneCountInString(valor) > maximo {
		return &ErroCampo{campo, fmt.Sprintf("maximo de %d caracteres", maximo)}
	}
	return nil
}

// Validar arruma os textos e devolve um recado, ainda sem ID nem data.
func Validar(autor, texto string) (Recado, error) {
	r := Recado{Autor: strings.TrimSpace(autor), Texto: strings.TrimSpace(texto)}
	var erros Erros
	if err := conferir("autor", r.Autor, autorMaximo); err != nil {
		erros = append(erros, err)
	}
	if err := conferir("texto", r.Texto, textoMaximo); err != nil {
		erros = append(erros, err)
	}
	if len(erros) > 0 {
		return Recado{}, erros
	}
	return r, nil
}

// Armazem guarda os recados.
type Armazem interface {
	// Incluir preenche o ID.
	Incluir(r Recado) (Recado, error)
	// Listar devolve uma pagina, do mais novo para o mais antigo, e o
	// total de recados achados.
	Listar(busca string, pagina, tamanho int) (r []Recado, total int, err error)
	Apagar(id int) error
}

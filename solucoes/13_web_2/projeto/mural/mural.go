// Package mural tem as regras dos recados.
package mural

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"exemplo.com/mural/contas"
)

const textoMaximo = 300

var (
	ErrNaoExiste = errors.New("recado nao existe")
	ErrTexto     = errors.New("o recado precisa ter de 1 a 300 caracteres")
)

// Recado deixado por uma conta.
type Recado struct {
	ID      int64
	AutorID int64
	Autor   string
	Texto   string
	Criado  time.Time
}

// Validar arruma o texto.
func Validar(texto string) (string, error) {
	texto = strings.TrimSpace(texto)
	if n := utf8.RuneCountInString(texto); n < 1 || n > textoMaximo {
		return "", ErrTexto
	}
	return texto, nil
}

// PodeApagar decide quem apaga um recado. A conta zero nao pode nada.
func PodeApagar(c contas.Conta, r Recado) bool {
	return c.ID != 0 && (c.Admin || c.ID == r.AutorID)
}

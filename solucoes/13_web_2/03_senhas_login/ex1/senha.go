// Package senha guarda e confere senhas.
package senha

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	minimoCaracteres = 10
	maximoBytes      = 72 // limite do bcrypt
)

var (
	ErrCurta = errors.New("a senha precisa ter pelo menos 10 caracteres")
	ErrLonga = errors.New("a senha pode ter no maximo 72 bytes")
	ErrComum = errors.New("essa senha e facil de adivinhar")
)

var comuns = []string{"1234567890", "0123456789", "senha12345", "qwertyuiop", "password123", "1q2w3e4r5t"}

// Validar diz se a senha pode ser usada por esse usuario.
func Validar(nome, senha string) error {
	switch {
	case utf8.RuneCountInString(senha) < minimoCaracteres:
		return ErrCurta
	case len(senha) > maximoBytes:
		return ErrLonga
	}
	igual := func(s string) bool { return strings.EqualFold(s, senha) }
	if igual(nome) || slices.ContainsFunc(comuns, igual) {
		return ErrComum
	}
	return nil
}

// Gerar devolve o texto que pode ser guardado.
func Gerar(senha string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	return string(hash), err
}

// Conferir diz se a senha e a que gerou o hash.
func Conferir(hash, senha string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(senha))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	return err == nil, err
}

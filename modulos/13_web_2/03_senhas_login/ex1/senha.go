// Package senha guarda e confere senhas.
package senha

import (
	"errors"

	_ "golang.org/x/crypto/bcrypt" // complete: tire o _ e use o pacote
)

var (
	ErrCurta = errors.New("a senha precisa ter pelo menos 10 caracteres")
	ErrLonga = errors.New("a senha pode ter no maximo 72 bytes")
	ErrComum = errors.New("essa senha e facil de adivinhar")
)

var comuns = []string{"1234567890", "0123456789", "senha12345", "qwertyuiop", "password123", "1q2w3e4r5t"}

// Validar diz se a senha pode ser usada por esse usuario.
func Validar(nome, senha string) error {
	return nil // complete
}

// Gerar devolve o texto que pode ser guardado.
func Gerar(senha string) (string, error) {
	return senha, nil // complete
}

// Conferir diz se a senha e a que gerou o hash.
func Conferir(hash, senha string) (bool, error) {
	return hash == senha, nil // complete
}

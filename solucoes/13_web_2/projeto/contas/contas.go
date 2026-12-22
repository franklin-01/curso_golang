// Package contas tem as regras das contas e das senhas.
package contas

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNome      = errors.New("o nome precisa ter de 3 a 20 letras sem acento, algarismos ou _")
	ErrSenha     = errors.New("a senha precisa ter pelo menos 10 caracteres, e no maximo 72 bytes")
	ErrExiste    = errors.New("esse nome ja esta em uso")
	ErrNaoExiste = errors.New("conta nao existe")
	ErrLogin     = errors.New("nome ou senha errados")
)

var formatoNome = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

// Conta de um usuario. A conta zero quer dizer que ninguem entrou.
type Conta struct {
	ID    int64
	Nome  string
	Admin bool
}

// Normalizar deixa o nome como ele e guardado.
func Normalizar(nome string) string { return strings.ToLower(strings.TrimSpace(nome)) }

// ValidarNome confere um nome ja normalizado.
func ValidarNome(nome string) error {
	if !formatoNome.MatchString(nome) {
		return ErrNome
	}
	return nil
}

// Senhas gera e confere hashes. Crie com NovasSenhas.
type Senhas struct {
	custo int
	falso string // comparado quando a conta nao existe
}

// NovasSenhas usa o custo dado para o bcrypt.
func NovasSenhas(custo int) (*Senhas, error) {
	falso, err := bcrypt.GenerateFromPassword([]byte("ninguem usa esta senha"), custo)
	return &Senhas{custo: custo, falso: string(falso)}, err
}

// Gerar confere as regras e devolve o hash da senha.
func (s *Senhas) Gerar(senha string) (string, error) {
	if utf8.RuneCountInString(senha) < 10 || len(senha) > 72 {
		return "", ErrSenha
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), s.custo)
	return string(hash), err
}

// Conferir devolve nil ou ErrLogin. Com o hash vazio (conta que nao
// existe), demora o mesmo tempo.
func (s *Senhas) Conferir(hash, senha string) error {
	existe := hash != ""
	if !existe {
		hash = s.falso
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(senha))
	if !existe || errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrLogin
	}
	return err
}

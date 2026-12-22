// Package contas guarda contas de usuarios na memoria.
package contas

import (
	"errors"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNome   = errors.New("o nome precisa ter de 3 a 20 letras, algarismos ou _")
	ErrSenha  = errors.New("a senha precisa ter pelo menos 10 caracteres, e no maximo 72 bytes")
	ErrExiste = errors.New("esse nome ja esta em uso")
	ErrLogin  = errors.New("nome ou senha errados")
)

var formatoNome = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

// Contas de usuarios. Crie com Novo.
type Contas struct {
	custo int
	falso []byte // hash comparado quando o nome nao existe

	mu     sync.Mutex
	hashes map[string][]byte // por nome; protegido por mu
}

// Novo cria um conjunto vazio, com o custo do bcrypt.
func Novo(custo int) *Contas {
	falso, err := bcrypt.GenerateFromPassword([]byte("ninguem usa esta senha"), custo)
	if err != nil {
		panic(err) // o custo esta fora dos limites: e um erro de programacao
	}
	return &Contas{custo: custo, falso: falso, hashes: make(map[string][]byte)}
}

func (c *Contas) gerar(senha string) ([]byte, error) {
	if utf8.RuneCountInString(senha) < 10 || len(senha) > 72 {
		return nil, ErrSenha
	}
	return bcrypt.GenerateFromPassword([]byte(senha), c.custo)
}

// Cadastrar cria uma conta.
func (c *Contas) Cadastrar(nome, senha string) error {
	nome = strings.ToLower(nome)
	if !formatoNome.MatchString(nome) {
		return ErrNome
	}
	hash, err := c.gerar(senha)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, existe := c.hashes[nome]; existe {
		return ErrExiste
	}
	c.hashes[nome] = hash
	return nil
}

// Entrar confere o nome e a senha.
func (c *Contas) Entrar(nome, senha string) error {
	c.mu.Lock()
	hash, existe := c.hashes[strings.ToLower(nome)]
	c.mu.Unlock()
	if !existe {
		hash = c.falso
	}
	err := bcrypt.CompareHashAndPassword(hash, []byte(senha))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) || !existe {
		return ErrLogin
	}
	return err
}

// TrocarSenha exige a senha atual.
func (c *Contas) TrocarSenha(nome, atual, nova string) error {
	if err := c.Entrar(nome, atual); err != nil {
		return err
	}
	hash, err := c.gerar(nova)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hashes[strings.ToLower(nome)] = hash
	return nil
}

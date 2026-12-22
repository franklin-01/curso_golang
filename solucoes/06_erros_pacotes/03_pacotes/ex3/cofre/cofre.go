// Package cofre guarda itens protegidos por senha.
package cofre

import "errors"

var (
	// ErrSenha indica que a senha nao confere.
	ErrSenha = errors.New("senha incorreta")
	// ErrFechado indica que o cofre precisa ser aberto antes.
	ErrFechado = errors.New("cofre fechado")
)

// Cofre guarda itens. Crie com Novo.
type Cofre struct {
	senha  string
	aberto bool
	itens  []string
}

// Novo cria um cofre fechado e vazio.
func Novo(senha string) *Cofre {
	return &Cofre{senha: senha}
}

// Abrir destranca o cofre.
func (c *Cofre) Abrir(senha string) error {
	if senha != c.senha {
		return ErrSenha
	}
	c.aberto = true
	return nil
}

// Fechar tranca o cofre.
func (c *Cofre) Fechar() {
	c.aberto = false
}

// Guardar poe um item no cofre aberto.
func (c *Cofre) Guardar(item string) error {
	if !c.aberto {
		return ErrFechado
	}
	c.itens = append(c.itens, item)
	return nil
}

// Quantidade diz quantos itens ha.
func (c *Cofre) Quantidade() int {
	return len(c.itens)
}

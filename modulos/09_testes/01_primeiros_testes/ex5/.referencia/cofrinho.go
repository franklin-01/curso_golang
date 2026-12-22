// Package cofrinho guarda dinheiro ate uma meta.
package cofrinho

import "errors"

// Os erros devolvidos pelo Cofrinho.
var (
	ErrValor    = errors.New("valor invalido")
	ErrQuebrado = errors.New("cofrinho quebrado")
)

// Cofrinho junta dinheiro. Crie com Novo.
type Cofrinho struct {
	meta     int
	total    int
	quebrado bool
}

// Novo cria um cofrinho vazio.
func Novo(meta int) *Cofrinho { return &Cofrinho{meta: meta} }

// Guardar soma um valor ao total.
func (c *Cofrinho) Guardar(valor int) error {
	if c.quebrado {
		return ErrQuebrado
	}
	if valor < 1 {
		return ErrValor
	}
	c.total += valor
	return nil
}

// Total diz quanto ha no cofrinho.
func (c *Cofrinho) Total() int { return c.total }

// Falta diz quanto falta para a meta, sem ficar negativo.
func (c *Cofrinho) Falta() int { return max(c.meta-c.total, 0) }

// Quebrar devolve todo o dinheiro. So funciona uma vez.
func (c *Cofrinho) Quebrar() (int, error) {
	if c.quebrado {
		return 0, ErrQuebrado
	}
	total := c.total
	c.total = 0
	c.quebrado = true
	return total, nil
}

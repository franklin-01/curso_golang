// Package pedido fecha pedidos de uma loja.
package pedido

import "fmt"

// Cobrador cobra um valor de um cliente.
type Cobrador interface {
	Cobrar(cliente string, valor int) error
}

// Carteiro envia mensagens.
type Carteiro interface {
	Enviar(cliente, mensagem string) error
}

// Loja fecha pedidos.
type Loja struct {
	cobrador Cobrador
	carteiro Carteiro
}

// Nova cria uma loja com as suas dependencias.
func Nova(c Cobrador, m Carteiro) *Loja {
	return &Loja{cobrador: c, carteiro: m}
}

// Fechar cobra e depois avisa o cliente.
func (l *Loja) Fechar(cliente string, valor int) error {
	if err := l.cobrador.Cobrar(cliente, valor); err != nil {
		return fmt.Errorf("cobrar %s: %w", cliente, err)
	}
	return l.carteiro.Enviar(cliente, fmt.Sprintf("Pago: %d", valor))
}

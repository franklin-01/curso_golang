// Package viagem compra voo e hotel juntos, ou nenhum dos dois.
package viagem

import (
	"errors"
	"fmt"
)

// Reservador reserva e cancela um servico.
type Reservador interface {
	Reservar(cliente string) (codigo string, err error)
	Cancelar(codigo string) error
}

// Cobrador cobra um valor.
type Cobrador interface {
	Cobrar(cliente string, valor int) error
}

// Compra tem os codigos das reservas.
type Compra struct {
	Voo, Hotel string
}

// Agencia vende viagens. Crie com Nova.
type Agencia struct {
	voo, hotel Reservador
	cobrador   Cobrador
}

// Nova cria uma agencia.
func Nova(voo, hotel Reservador, c Cobrador) *Agencia {
	return &Agencia{voo: voo, hotel: hotel, cobrador: c}
}

// reserva lembra como desfazer o que foi feito.
type reserva struct {
	servico Reservador
	codigo  string
}

// desfazer cancela as reservas e junta todos os erros.
func desfazer(etapa string, causa error, reservas ...reserva) error {
	erros := []error{fmt.Errorf("%s: %w", etapa, causa)}
	for _, r := range reservas {
		if err := r.servico.Cancelar(r.codigo); err != nil {
			erros = append(erros, err)
		}
	}
	return errors.Join(erros...)
}

func reservar(s Reservador, cliente string) (reserva, error) {
	codigo, err := s.Reservar(cliente)
	return reserva{servico: s, codigo: codigo}, err
}

// Comprar reserva o voo e o hotel e cobra. Se algo falha, desfaz tudo.
func (a *Agencia) Comprar(cliente string, valor int) (Compra, error) {
	voo, err := reservar(a.voo, cliente)
	if err != nil {
		return Compra{}, desfazer("voo", err)
	}
	hotel, err := reservar(a.hotel, cliente)
	if err != nil {
		return Compra{}, desfazer("hotel", err, voo)
	}
	if err := a.cobrador.Cobrar(cliente, valor); err != nil {
		return Compra{}, desfazer("cobranca", err, hotel, voo)
	}
	return Compra{Voo: voo.codigo, Hotel: hotel.codigo}, nil
}

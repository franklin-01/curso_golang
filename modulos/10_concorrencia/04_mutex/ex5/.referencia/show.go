// Package show vende assentos, com reserva por tempo limitado.
package show

import (
	"errors"
	"sync"
	"time"
)

// Os erros devolvidos pelo Show.
var (
	ErrAssento    = errors.New("assento nao existe")
	ErrOcupado    = errors.New("assento ocupado")
	ErrSemReserva = errors.New("sem reserva valida")
)

type assento struct {
	cliente string
	vence   time.Time
	vendido bool
}

// livre diz se qualquer cliente pode segurar o assento.
func (a *assento) livre(agora time.Time) bool {
	return !a.vendido && !agora.Before(a.vence)
}

// Show pode ser usado por varias goroutines. Crie com Novo.
type Show struct {
	prazo time.Duration
	agora func() time.Time

	mu       sync.Mutex
	assentos []assento // protegido por mu
	vendidos int       // protegido por mu
}

// Novo cria um show com assentos numerados a partir de 1.
func Novo(assentos int, prazo time.Duration, agora func() time.Time) *Show {
	return &Show{prazo: prazo, agora: agora, assentos: make([]assento, assentos)}
}

// pegar precisa ser chamado com mu.
func (s *Show) pegar(numero int) (*assento, error) {
	if numero < 1 || numero > len(s.assentos) {
		return nil, ErrAssento
	}
	return &s.assentos[numero-1], nil
}

// Segurar reserva o assento pelo prazo, ou renova a reserva do cliente.
func (s *Show) Segurar(numero int, cliente string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.pegar(numero)
	if err != nil {
		return err
	}
	agora := s.agora()
	if a.vendido {
		return ErrOcupado
	}
	if !a.livre(agora) && a.cliente != cliente {
		return ErrOcupado
	}
	a.cliente = cliente
	a.vence = agora.Add(s.prazo)
	return nil
}

// Pagar vende o assento para quem o segura.
func (s *Show) Pagar(numero int, cliente string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.pegar(numero)
	if err != nil {
		return err
	}
	if a.cliente != cliente || a.vendido || a.livre(s.agora()) {
		return ErrSemReserva
	}
	a.vendido = true
	s.vendidos++
	return nil
}

// Livres devolve os numeros dos assentos livres, em ordem.
func (s *Show) Livres() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	agora := s.agora()
	livres := []int{}
	for i := range s.assentos {
		if s.assentos[i].livre(agora) {
			livres = append(livres, i+1)
		}
	}
	return livres
}

// Vendidos diz quantos assentos foram pagos.
func (s *Show) Vendidos() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.vendidos
}

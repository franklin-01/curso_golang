package show_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"show"
)

type relogio struct{ hora time.Time }

func (r *relogio) agora() time.Time        { return r.hora }
func (r *relogio) avancar(d time.Duration) { r.hora = r.hora.Add(d) }

func novo() (*show.Show, *relogio) {
	r := &relogio{hora: time.Date(2026, 5, 1, 20, 0, 0, 0, time.UTC)}
	return show.Novo(3, time.Minute, r.agora), r
}

func deve(t *testing.T, err, esperado error) {
	t.Helper()
	if !errors.Is(err, esperado) {
		t.Errorf("o erro foi %v; esperado %v", err, esperado)
	}
}

func TestVenda(t *testing.T) {
	s, r := novo()
	deve(t, s.Segurar(2, "ana"), nil)
	deve(t, s.Pagar(2, "ana"), nil)
	r.avancar(time.Hour)
	deve(t, s.Segurar(2, "ana"), show.ErrOcupado)
	if s.Vendidos() != 1 || !slices.Equal(s.Livres(), []int{1, 3}) {
		t.Errorf("Vendidos() = %d, Livres() = %v; esperado 1 e [1 3]", s.Vendidos(), s.Livres())
	}
}

func TestAssentoInexistente(t *testing.T) {
	s, _ := novo()
	deve(t, s.Segurar(0, "ana"), show.ErrAssento)
	deve(t, s.Segurar(4, "ana"), show.ErrAssento)
	deve(t, s.Pagar(4, "ana"), show.ErrAssento)
}

func TestOutroCliente(t *testing.T) {
	s, _ := novo()
	deve(t, s.Segurar(1, "ana"), nil)
	deve(t, s.Segurar(1, "rui"), show.ErrOcupado)
	deve(t, s.Pagar(1, "rui"), show.ErrSemReserva)
}

func TestPrazo(t *testing.T) {
	s, r := novo()
	deve(t, s.Segurar(1, "ana"), nil)
	r.avancar(time.Minute)
	deve(t, s.Pagar(1, "ana"), show.ErrSemReserva)
	deve(t, s.Segurar(1, "rui"), nil)
}

func TestRenovar(t *testing.T) {
	s, r := novo()
	deve(t, s.Segurar(1, "ana"), nil)
	r.avancar(40 * time.Second)
	deve(t, s.Segurar(1, "ana"), nil)
	r.avancar(40 * time.Second)
	deve(t, s.Pagar(1, "ana"), nil)
}

func TestDisputa(t *testing.T) {
	s, _ := novo()
	var ganhadores atomic.Int64
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if s.Segurar(1, fmt.Sprint("cliente ", i)) == nil {
				ganhadores.Add(1)
			}
		}()
	}
	wg.Wait()
	if ganhadores.Load() != 1 {
		t.Errorf("%d clientes seguraram o mesmo assento; esperado 1", ganhadores.Load())
	}
}

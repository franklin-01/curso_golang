package show_test

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"show"
)

func TestCorretor(t *testing.T) {
	hora := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	s := show.Novo(3, time.Minute, func() time.Time { return hora })
	erro := func(passo string, err, certo error) {
		t.Helper()
		if !errors.Is(err, certo) {
			t.Errorf("%s: o erro foi %v; o certo e %v", passo, err, certo)
		}
	}
	erro("segurar o 0", s.Segurar(0, "a"), show.ErrAssento)
	erro("segurar o 4", s.Segurar(4, "a"), show.ErrAssento)
	erro("pagar o 4", s.Pagar(4, "a"), show.ErrAssento)
	erro("pagar sem segurar", s.Pagar(1, "a"), show.ErrSemReserva)
	erro("segurar o 1", s.Segurar(1, "a"), nil)
	erro("outro cliente", s.Segurar(1, "b"), show.ErrOcupado)
	erro("pagar o que e de outro", s.Pagar(1, "b"), show.ErrSemReserva)
	hora = hora.Add(50 * time.Second)
	erro("renovar", s.Segurar(1, "a"), nil)
	hora = hora.Add(59 * time.Second)
	erro("ainda no prazo renovado", s.Segurar(1, "b"), show.ErrOcupado)
	if l := fmt.Sprint(s.Livres()); l != "[2 3]" {
		t.Errorf("Livres() = %s; o certo e [2 3]", l)
	}
	hora = hora.Add(time.Second)
	erro("pagar com o prazo vencido", s.Pagar(1, "a"), show.ErrSemReserva)
	if l := fmt.Sprint(s.Livres()); l != "[1 2 3]" {
		t.Errorf("com o prazo vencido, Livres() = %s; o certo e [1 2 3]", l)
	}
	erro("segurar o vencido", s.Segurar(1, "b"), nil)
	erro("pagar", s.Pagar(1, "b"), nil)
	hora = hora.Add(time.Hour)
	erro("segurar um vendido", s.Segurar(1, "b"), show.ErrOcupado)
	if s.Vendidos() != 1 {
		t.Errorf("Vendidos() = %d; o certo e 1", s.Vendidos())
	}
	if err := s.Pagar(1, "b"); err == nil || s.Vendidos() != 1 {
		t.Errorf("pagar duas vezes devolveu %v e deixou %d vendidos", err, s.Vendidos())
	}
	if l := show.Novo(0, 1, time.Now).Livres(); l == nil {
		t.Errorf("sem assentos livres, Livres() devolveu nil")
	}
}

func TestCorretorDisputa(t *testing.T) {
	s := show.Novo(5, time.Minute, time.Now)
	var vendas atomic.Int64
	var wg sync.WaitGroup
	for i := range 200 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := fmt.Sprint("c", i)
			s.Livres()
			if s.Segurar(i%5+1, c) == nil && s.Pagar(i%5+1, c) == nil {
				vendas.Add(1)
			}
		}()
	}
	wg.Wait()
	if vendas.Load() != 5 || s.Vendidos() != 5 {
		t.Errorf("houve %d vendas para 5 assentos, e Vendidos() = %d", vendas.Load(), s.Vendidos())
	}
}

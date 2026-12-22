package cambio_test

import (
	"errors"
	"testing"
	"time"

	"cambio"
)

type fonteFalsa struct {
	cotacao  float64
	erro     error
	chamadas int
}

func (f *fonteFalsa) Cotacao() (float64, error) {
	f.chamadas++
	return f.cotacao, f.erro
}

// cena junta o conversor com a fonte e o relogio que o teste controla.
type cena struct {
	fonte *fonteFalsa
	agora time.Time
	c     *cambio.Conversor
}

func nova(cotacao float64) *cena {
	s := &cena{fonte: &fonteFalsa{cotacao: cotacao}, agora: time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)}
	s.c = cambio.Novo(s.fonte, func() time.Time { return s.agora })
	return s
}

func (s *cena) confere(t *testing.T, dolares, esperado float64, chamadas int) {
	t.Helper()
	r, err := s.c.EmReais(dolares)
	if err != nil || r != esperado {
		t.Errorf("EmReais(%v) = %v, %v; esperado %v", dolares, r, err, esperado)
	}
	if s.fonte.chamadas != chamadas {
		t.Errorf("a fonte foi chamada %d vez(es); esperado %d", s.fonte.chamadas, chamadas)
	}
}

func TestConverte(t *testing.T) { nova(5).confere(t, 10, 50, 1) }

func TestGuardaPorUmaHora(t *testing.T) {
	s := nova(5)
	s.confere(t, 1, 5, 1)
	s.fonte.cotacao = 6
	s.agora = s.agora.Add(59 * time.Minute)
	s.confere(t, 1, 5, 1)
	s.agora = s.agora.Add(time.Minute)
	s.confere(t, 1, 6, 2)
}

func TestFalhaUsaACotacaoVelha(t *testing.T) {
	s := nova(5)
	s.confere(t, 1, 5, 1)
	s.fonte.erro = errors.New("sem rede")
	s.agora = s.agora.Add(2 * time.Hour)
	s.confere(t, 1, 5, 2)
	s.confere(t, 1, 5, 3)
}

func TestSemNenhumaCotacao(t *testing.T) {
	s := nova(5)
	s.fonte.erro = errors.New("sem rede")
	if _, err := s.c.EmReais(1); !errors.Is(err, cambio.ErrSemCotacao) {
		t.Errorf("o erro foi %v; esperado ErrSemCotacao", err)
	}
}

func TestCotacaoZero(t *testing.T) {
	if _, err := nova(0).c.EmReais(1); !errors.Is(err, cambio.ErrSemCotacao) {
		t.Errorf("o erro foi %v; esperado ErrSemCotacao", err)
	}
}

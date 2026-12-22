// Package cambio converte dolares em reais.
package cambio

import (
	"errors"
	"fmt"
	"time"
)

// ErrSemCotacao indica que nao foi possivel obter nenhuma cotacao.
var ErrSemCotacao = errors.New("sem cotacao")

const validade = time.Hour

// Fonte informa quantos reais vale um dolar.
type Fonte interface {
	Cotacao() (float64, error)
}

// Conversor guarda a ultima cotacao por uma hora.
type Conversor struct {
	fonte   Fonte
	agora   func() time.Time
	cotacao float64
	quando  time.Time
}

// Novo cria um conversor.
func Novo(fonte Fonte, agora func() time.Time) *Conversor {
	return &Conversor{fonte: fonte, agora: agora}
}

func (c *Conversor) atualizar() error {
	if c.cotacao > 0 && c.agora().Sub(c.quando) < validade {
		return nil
	}
	nova, err := c.fonte.Cotacao()
	if err == nil && nova <= 0 {
		err = fmt.Errorf("cotacao invalida: %v", nova)
	}
	if err != nil {
		if c.cotacao > 0 {
			return nil // melhor uma cotacao velha do que nenhuma
		}
		return fmt.Errorf("%w: %v", ErrSemCotacao, err)
	}
	c.cotacao, c.quando = nova, c.agora()
	return nil
}

// EmReais converte um valor em dolares.
func (c *Conversor) EmReais(dolares float64) (float64, error) {
	if err := c.atualizar(); err != nil {
		return 0, err
	}
	return dolares * c.cotacao, nil
}

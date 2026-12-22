package cofrinho_test

import (
	"errors"
	"testing"

	"cofrinho"
)

func TestCorretor(t *testing.T) {
	c := cofrinho.Novo(10)
	if c.Total() != 0 || c.Falta() != 10 {
		t.Errorf("no inicio, Total() = %d e Falta() = %d; o certo e 0 e 10", c.Total(), c.Falta())
	}
	if err := c.Guardar(4); err != nil {
		t.Errorf("Guardar(4) devolveu %v", err)
	}
	for _, v := range []int{0, -3} {
		if err := c.Guardar(v); !errors.Is(err, cofrinho.ErrValor) {
			t.Errorf("Guardar(%d) devolveu %v; o certo e ErrValor", v, err)
		}
	}
	if err := c.Guardar(1); err != nil || c.Total() != 5 || c.Falta() != 5 {
		t.Errorf("com 5 guardados, Total() = %d e Falta() = %d", c.Total(), c.Falta())
	}
	c.Guardar(100)
	if c.Falta() != 0 {
		t.Errorf("acima da meta, Falta() = %d; o certo e 0", c.Falta())
	}
	if n, err := c.Quebrar(); n != 105 || err != nil || c.Total() != 0 {
		t.Errorf("Quebrar devolveu %d e %v, e deixou o total em %d", n, err, c.Total())
	}
	if n, err := c.Quebrar(); n != 0 || !errors.Is(err, cofrinho.ErrQuebrado) {
		t.Errorf("Quebrar de novo devolveu %d e %v; o certo e 0 e ErrQuebrado", n, err)
	}
	if err := c.Guardar(1); !errors.Is(err, cofrinho.ErrQuebrado) || c.Total() != 0 {
		t.Errorf("Guardar no cofrinho quebrado devolveu %v", err)
	}
}

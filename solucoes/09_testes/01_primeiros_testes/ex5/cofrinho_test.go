package cofrinho_test

import (
	"errors"
	"testing"

	"cofrinho"
)

func TestNovo(t *testing.T) {
	c := cofrinho.Novo(100)
	if c.Total() != 0 || c.Falta() != 100 {
		t.Errorf("novo: Total() = %d, Falta() = %d; esperado 0 e 100", c.Total(), c.Falta())
	}
}

func TestGuardarSoma(t *testing.T) {
	c := cofrinho.Novo(100)
	c.Guardar(30)
	if err := c.Guardar(1); err != nil {
		t.Fatalf("Guardar(1) devolveu o erro %v", err)
	}
	if c.Total() != 31 || c.Falta() != 69 {
		t.Errorf("Total() = %d, Falta() = %d; esperado 31 e 69", c.Total(), c.Falta())
	}
}

func TestValorInvalido(t *testing.T) {
	c := cofrinho.Novo(100)
	if err := c.Guardar(0); !errors.Is(err, cofrinho.ErrValor) {
		t.Errorf("Guardar(0) devolveu %v; esperado ErrValor", err)
	}
	if c.Total() != 0 {
		t.Errorf("um erro mudou o total para %d", c.Total())
	}
}

func TestAlemDaMeta(t *testing.T) {
	c := cofrinho.Novo(10)
	c.Guardar(50)
	if c.Falta() != 0 {
		t.Errorf("Falta() = %d; esperado 0", c.Falta())
	}
}

func TestQuebrar(t *testing.T) {
	c := cofrinho.Novo(10)
	c.Guardar(7)
	if n, err := c.Quebrar(); n != 7 || err != nil {
		t.Errorf("Quebrar() = %d, %v; esperado 7, nil", n, err)
	}
	if c.Total() != 0 {
		t.Errorf("depois de quebrar, Total() = %d; esperado 0", c.Total())
	}
}

func TestDepoisDeQuebrado(t *testing.T) {
	c := cofrinho.Novo(10)
	c.Quebrar()
	if _, err := c.Quebrar(); !errors.Is(err, cofrinho.ErrQuebrado) {
		t.Errorf("o segundo Quebrar devolveu %v; esperado ErrQuebrado", err)
	}
	if err := c.Guardar(5); !errors.Is(err, cofrinho.ErrQuebrado) {
		t.Errorf("Guardar devolveu %v; esperado ErrQuebrado", err)
	}
}

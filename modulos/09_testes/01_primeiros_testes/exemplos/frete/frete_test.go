package frete_test

import (
	"errors"
	"testing"

	"frete"
)

func TestPesoPequeno(t *testing.T) {
	r, err := frete.Calcular(5)
	if err != nil {
		t.Fatalf("Calcular(5) devolveu o erro %v", err)
	}
	if r != 10 {
		t.Errorf("Calcular(5) = %d; esperado 10", r)
	}
}

func TestPesoGrande(t *testing.T) {
	if r, _ := frete.Calcular(6); r != 12 {
		t.Errorf("Calcular(6) = %d; esperado 12", r)
	}
}

func TestPesoInvalido(t *testing.T) {
	if _, err := frete.Calcular(0); !errors.Is(err, frete.ErrPeso) {
		t.Errorf("Calcular(0) devolveu o erro %v; esperado ErrPeso", err)
	}
}

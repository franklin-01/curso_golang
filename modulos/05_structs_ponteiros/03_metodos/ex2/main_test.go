package main

import "testing"

func TestContador(t *testing.T) {
	c := NovoContador(1)
	if c.Sair() || c.Total() != 0 {
		t.Errorf("Sair com a loja vazia deve devolver false")
	}
	if !c.Entrar() || c.Total() != 1 {
		t.Errorf("depois de uma entrada, Total() = %d; o certo e 1", c.Total())
	}
	if c.Entrar() || c.Total() != 1 {
		t.Errorf("Entrar acima do limite deve devolver false e nao mudar o total")
	}
	if !c.Sair() || c.Total() != 0 {
		t.Errorf("depois de sair, Total() = %d; o certo e 0", c.Total())
	}
}

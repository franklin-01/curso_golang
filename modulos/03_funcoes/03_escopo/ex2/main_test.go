package main

import "testing"

func TestCompra(t *testing.T) {
	if r := comEntrega(10); r != 15 {
		t.Errorf("comEntrega(10) devolveu %v; o certo e 15", r)
	}
	if r := comDesconto(50); r != 45 {
		t.Errorf("comDesconto(50) devolveu %v; o certo e 45", r)
	}
	if taxaEntrega != 5.0 || percentualDesconto != 10.0 {
		t.Errorf("as constantes nao tem os valores pedidos")
	}
}

package main

import (
	"errors"
	"testing"
)

func TestPagar(t *testing.T) {
	v, c := &Vale{Saldo: 10}, &Cartao{Limite: 100, Fatura: 95}
	formas := []Pagador{c, v}
	if nome, err := pagar(formas, 10); nome != "vale" || err != nil || v.Saldo != 0 || c.Fatura != 95 {
		t.Errorf("pagar 10 devolveu %q e %v; saldo %d, fatura %d", nome, err, v.Saldo, c.Fatura)
	}
	if nome, err := pagar(formas, 5); nome != "cartao" || err != nil || c.Fatura != 100 {
		t.Errorf("pagar 5 devolveu %q e %v; fatura %d (o limite exato e aceito)", nome, err, c.Fatura)
	}
	nome, err := pagar(formas, 1)
	if nome != "" || !errors.Is(err, ErrRecusado) || err.Error() != "nenhuma forma aceitou 1: pagamento recusado" {
		t.Errorf("sem dinheiro, pagar devolveu %q e %v", nome, err)
	}
	if err := v.Pagar(1); !errors.Is(err, ErrRecusado) {
		t.Errorf("o vale vazio devolveu %v", err)
	}
}

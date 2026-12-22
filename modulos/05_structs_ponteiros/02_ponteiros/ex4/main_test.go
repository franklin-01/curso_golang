package main

import "testing"

func TestTransferir(t *testing.T) {
	c := []Conta{{Dono: "a", Saldo: 10}, {Dono: "b", Saldo: 0}}
	a, b := buscar(c, "a"), buscar(c, "b")
	if a == nil || b == nil || buscar(c, "z") != nil {
		t.Fatalf("buscar deve achar a e b, e devolver nil para z")
	}
	if r := transferir(a, b, 10); r != "" || c[0].Saldo != 0 || c[1].Saldo != 10 {
		t.Errorf("transferir 10 de a para b: resposta %q, contas %+v", r, c)
	}
	for _, k := range []struct {
		de, para *Conta
		valor    int
		certo    string
	}{{nil, b, 1, "conta nao encontrada"}, {a, nil, 1, "conta nao encontrada"}, {b, a, 0, "valor invalido"}, {b, a, 11, "saldo insuficiente"}} {
		if r := transferir(k.de, k.para, k.valor); r != k.certo {
			t.Errorf("a resposta foi %q; o certo e %q", r, k.certo)
		}
	}
	if c[0].Saldo != 0 || c[1].Saldo != 10 {
		t.Errorf("uma transferencia recusada mudou os saldos: %+v", c)
	}
}

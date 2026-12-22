package main

import (
	"fmt"
	"testing"
)

func TestDinheiro(t *testing.T) {
	for d, certo := range map[Dinheiro]string{1250: "R$ 12,50", 5: "R$ 0,05", 0: "R$ 0,00", -5: "-R$ 0,05", -1234: "-R$ 12,34", 100: "R$ 1,00"} {
		if r := fmt.Sprint(d); r != certo {
			t.Errorf("Dinheiro(%d) aparece como %q; o certo e %q", int(d), r, certo)
		}
	}
	if r := (Item{Nome: "x", Preco: 199, Quantidade: 3}).Subtotal(); r != 597 {
		t.Errorf("Subtotal de 3 x 1,99 devolveu %d centavos; o certo e 597", int(r))
	}
	if r := Dinheiro(10).Vezes(4); r != 40 {
		t.Errorf("Dinheiro(10).Vezes(4) devolveu %d centavos; o certo e 40", int(r))
	}
}

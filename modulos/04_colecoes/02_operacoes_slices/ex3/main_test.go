package main

import (
	"fmt"
	"testing"
)

func TestLista(t *testing.T) {
	l := []string{"a", "b", "c"}
	if r, ok := adicionar(l, "b"); ok || len(r) != 3 {
		t.Errorf("adicionar um repetido devolveu %v e %v", r, ok)
	}
	if r, ok := adicionar(l, "d"); !ok || fmt.Sprint(r) != "[a b c d]" {
		t.Errorf("adicionar(d) devolveu %v e %v; o certo e [a b c d] e true", r, ok)
	}
	for nome, certo := range map[string]string{"a": "[b c]", "b": "[a c]", "c": "[a b]"} {
		if r, ok := remover(l, nome); !ok || fmt.Sprint(r) != certo {
			t.Errorf("remover(%s) devolveu %v e %v; o certo e %s e true", nome, r, ok, certo)
		}
	}
	if r, ok := remover(l, "z"); ok || len(r) != 3 {
		t.Errorf("remover quem nao esta devolveu %v e %v", r, ok)
	}
	if fmt.Sprint(l) != "[a b c]" {
		t.Errorf("a lista original mudou para %v", l)
	}
}

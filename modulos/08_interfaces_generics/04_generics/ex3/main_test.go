package main

import (
	"fmt"
	"testing"
)

type ponto struct{ x, y int }

func TestConjunto(t *testing.T) {
	c := NovoConjunto(3, 1, 3)
	if c.Tamanho() != 2 || c.Adicionar(1) || !c.Adicionar(5) || !c.Contem(5) {
		t.Errorf("Adicionar, Contem ou Tamanho esta errado: %v", Ordenados(c))
	}
	c.Remover(3)
	c.Remover(99)
	d := NovoConjunto(5, 9)
	if u, i := fmt.Sprint(Ordenados(c.Uniao(d))), fmt.Sprint(Ordenados(c.Intersecao(d))); u != "[1 5 9]" || i != "[5]" {
		t.Errorf("Uniao = %s e Intersecao = %s; o certo e [1 5 9] e [5]", u, i)
	}
	if c.Tamanho() != 2 || d.Tamanho() != 2 {
		t.Errorf("os conjuntos originais foram alterados")
	}
	p := NovoConjunto(ponto{1, 2})
	if !p.Contem(ponto{1, 2}) || p.Contem(ponto{2, 1}) {
		t.Errorf("o conjunto deve funcionar com structs")
	}
	if NovoConjunto[string]().Tamanho() != 0 {
		t.Errorf("um conjunto novo sem itens deve ter tamanho 0")
	}
}

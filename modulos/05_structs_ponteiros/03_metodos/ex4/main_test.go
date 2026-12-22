package main

import "testing"

func TestPilha(t *testing.T) {
	var p Pilha
	if _, ok := p.Desempilhar(); ok {
		t.Errorf("Desempilhar com a pilha vazia deve devolver false")
	}
	if _, ok := p.Topo(); ok {
		t.Errorf("Topo com a pilha vazia deve devolver false")
	}
	p.Empilhar("a")
	p.Empilhar("b")
	if r, ok := p.Topo(); r != "b" || !ok || p.Tamanho() != 2 {
		t.Errorf("Topo() devolveu %q e Tamanho() %d; o certo e \"b\" e 2", r, p.Tamanho())
	}
	r1, _ := p.Desempilhar()
	r2, _ := p.Desempilhar()
	if r1 != "b" || r2 != "a" || p.Tamanho() != 0 {
		t.Errorf("a ordem de saida foi %q, %q; o certo e \"b\", \"a\"", r1, r2)
	}
}

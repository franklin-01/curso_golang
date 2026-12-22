package main

import "testing"

func TestProduto(t *testing.T) {
	p, ok := NovoProduto("cola", 4, 2)
	if !ok || p != (Produto{Nome: "cola", Preco: 4, Quantidade: 2}) {
		t.Errorf("NovoProduto(cola, 4, 2) devolveu %+v e %v", p, ok)
	}
	if r := valorTotal(p); r != 8 {
		t.Errorf("valorTotal devolveu %v; o certo e 8", r)
	}
	if _, ok := NovoProduto("", 1, 1); ok {
		t.Errorf("um nome vazio foi aceito")
	}
	if _, ok := NovoProduto("x", -1, 1); ok {
		t.Errorf("um preco negativo foi aceito")
	}
	if _, ok := NovoProduto("x", 1, -1); ok {
		t.Errorf("uma quantidade negativa foi aceita")
	}
	if _, ok := NovoProduto("amostra", 0, 0); !ok {
		t.Errorf("preco e quantidade zero devem ser aceitos")
	}
}

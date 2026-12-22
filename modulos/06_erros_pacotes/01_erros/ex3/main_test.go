package main

import "testing"

func TestLerProduto(t *testing.T) {
	p, err := lerProduto(" cola ; 2.5 ")
	if err != nil || p != (Produto{Nome: "cola", Preco: 2.5}) {
		t.Errorf("lerProduto(\" cola ; 2.5 \") devolveu %+v e %v", p, err)
	}
	for linha, certo := range map[string]string{"cola": "formato invalido", ";2": "nome vazio", "a;x": `preco invalido: "x"`, "a;-1": `preco invalido: "-1"`} {
		if _, err := lerProduto(linha); err == nil || err.Error() != certo {
			t.Errorf("lerProduto(%q) devolveu o erro %v; o certo e %s", linha, err, certo)
		}
	}
}

func TestLerLista(t *testing.T) {
	l, err := lerLista([]string{"a;1", "b;2"})
	if err != nil || len(l) != 2 {
		t.Errorf("lerLista com linhas validas devolveu %v e %v", l, err)
	}
	l, err = lerLista([]string{"a;1", "b;z", "c"})
	if l != nil || err == nil || err.Error() != `linha 2: preco invalido: "z"` {
		t.Errorf("lerLista com erro na linha 2 devolveu %v e %v", l, err)
	}
}

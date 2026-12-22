package main

import (
	"slices"
	"testing"
)

func TestProdutos(t *testing.T) {
	antes := slices.Clone(produtos)
	h := rotas()
	for url, certo := range map[string]string{
		"/produtos":                      "Cafe: 15\ncacau: 25\ncaneca: 25\nleite: 6\npao: 6\nqueijo: 40\n",
		"/produtos?busca=CA":             "Cafe: 15\ncacau: 25\ncaneca: 25\n",
		"/produtos?maximo=15":            "Cafe: 15\nleite: 6\npao: 6\n",
		"/produtos?ordem=preco&limite=4": "leite: 6\npao: 6\nCafe: 15\ncacau: 25\n",
		"/produtos?busca=ca&ordem=preco&maximo=25&limite=": "Cafe: 15\ncacau: 25\ncaneca: 25\n",
		"/produtos?limite=0":  "",
		"/produtos?busca=xyz": "",
	} {
		w := pedir(h, "GET", url, "")
		if w.Code != 200 || w.Body.String() != certo {
			t.Errorf("GET %s devolveu %d e:\n%so certo e 200 e:\n%s", url, w.Code, w.Body.String(), certo)
		}
	}
	for url, texto := range map[string]string{"/produtos?maximo=x": "maximo invalido", "/produtos?limite=-1": "limite invalido", "/produtos?ordem=cor": "ordem invalid"} {
		confere(t, "GET "+url, pedir(h, "GET", url, ""), 400, texto)
	}
	if !slices.Equal(antes, produtos) {
		t.Errorf("a lista global mudou de ordem")
	}
}

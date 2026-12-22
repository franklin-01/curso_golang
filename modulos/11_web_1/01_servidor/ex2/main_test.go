package main

import (
	"strings"
	"testing"
)

func TestRespostas(t *testing.T) {
	h := rotas()
	w := pedir(h, "GET", "/dados", "")
	confere(t, "/dados", w, 200, `{"curso": "Go"}`)
	if c := w.Result().Header.Get("Content-Type"); !strings.HasPrefix(c, "application/json") {
		t.Errorf("/dados: o Content-Type e %q; o certo e application/json", c)
	}
	confere(t, "/pedido", pedir(h, "GET", "/pedido", ""), 201, "pedido criado")
	w = pedir(h, "GET", "/antigo", "")
	confere(t, "/antigo", w, 301)
	if l := w.Header().Get("Location"); l != "/dados" {
		t.Errorf("/antigo: o Location e %q; o certo e /dados", l)
	}
	confere(t, "/cofre", pedir(h, "GET", "/cofre", ""), 403, "acesso proibido")
	confere(t, "/a/b", pedir(h, "GET", "/a/b", ""), 404, "pagina nao encontrada")
}

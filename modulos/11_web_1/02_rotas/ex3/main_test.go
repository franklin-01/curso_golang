package main

import (
	"strings"
	"testing"
)

func TestTextos(t *testing.T) {
	h := rotas()
	confere(t, "POST /contar", pedir(h, "POST", "/contar", "um dois\ntrês  quatro cinco"), 200, "linhas: 2\n", "palavras: 5\n")
	confere(t, "POST /contar com fim de linha", pedir(h, "POST", "/contar", "a\n\nb\n"), 200, "linhas: 3\n", "palavras: 2\n")
	w := pedir(h, "POST", "/maiusculas", "olá, mundo")
	confere(t, "POST /maiusculas", w, 200, "OLÁ, MUNDO")
	if c := w.Result().Header.Get("Content-Type"); c != "text/plain; charset=utf-8" {
		t.Errorf("o Content-Type e %q", c)
	}
	for _, url := range []string{"/contar", "/maiusculas"} {
		confere(t, "POST vazio em "+url, pedir(h, "POST", url, ""), 400, "texto vazio")
		confere(t, "POST de 1000 bytes em "+url, pedir(h, "POST", url, strings.Repeat("a", 1000)), 200)
		confere(t, "POST de 1001 bytes em "+url, pedir(h, "POST", url, strings.Repeat("a", 1001)), 413, "texto grande demais")
		confere(t, "GET "+url, pedir(h, "GET", url, ""), 405)
	}
}

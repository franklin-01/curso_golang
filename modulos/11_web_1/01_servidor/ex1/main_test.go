package main

import "testing"

func TestSite(t *testing.T) {
	h := rotas()
	confere(t, "GET /", pedir(h, "GET", "/", ""), 200, "Ola, web!")
	confere(t, "GET /sobre", pedir(h, "GET", "/sobre", ""), 200, "Feito em Go")
	confere(t, "GET /soma", pedir(h, "GET", "/soma", ""), 200, "2 + 2 = 4")
	confere(t, "GET /xyz", pedir(h, "GET", "/xyz", ""), 404)
}

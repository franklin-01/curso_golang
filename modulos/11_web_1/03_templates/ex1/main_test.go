package main

import (
	"strings"
	"testing"
)

func TestCardapio(t *testing.T) {
	h := rotas()
	w := pedir(h, "GET", "/", "")
	confere(t, "GET /", w, 200, "<h1>Almoco</h1>", "<ul>", "<li>Feijoada: 40</li>", "<li>Salada: 20 (vegetariano)</li>")
	if strings.Contains(w.Body.String(), "Fechado") {
		t.Errorf("com pratos, nao deve aparecer Fechado hoje")
	}
	w = pedir(h, "GET", "/vazio", "")
	confere(t, "GET /vazio", w, 200, "<h1>Jantar</h1>", "<p>Fechado hoje.</p>")
	if strings.Contains(w.Body.String(), "<ul>") {
		t.Errorf("sem pratos, nao deve haver a lista <ul>")
	}
	confere(t, "outros pratos", pedir(mostrar(Cardapio{"T", []Prato{{"X", 1, true}}}), "GET", "/", ""), 200, "<li>X: 1 (vegetariano)</li>")
}

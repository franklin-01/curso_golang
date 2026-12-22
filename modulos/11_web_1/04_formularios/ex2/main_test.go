package main

import (
	"strings"
	"testing"
)

func TestConversor(t *testing.T) {
	h := rotas()
	w := pedir(h, "GET", "/", "")
	confere(t, "GET /", w, 200, `name="valor"`, `name="para"`, "<form")
	if strings.Contains(w.Body.String(), " = ") {
		t.Errorf("sem valor, nao ha resultado")
	}
	confere(t, "100 para f", pedir(h, "GET", "/?valor=100&para=f", ""), 200, "<p>100 C = 212.0 F</p>", `value="100"`, `<option value="f" selected>`)
	w = pedir(h, "GET", "/?valor=212&para=c", "")
	confere(t, "212 para c", w, 200, "<p>212 F = 100.0 C</p>", `<option value="c" selected>`)
	if strings.Count(w.Body.String(), "selected") != 1 {
		t.Errorf("so uma opcao deve ter selected")
	}
	confere(t, "36,6", pedir(h, "GET", "/?valor=36,6&para=f", ""), 200, "36,6 C = 97.9 F")
	confere(t, "valor abc", pedir(h, "GET", "/?valor=abc&para=f", ""), 422, "valor invalido", `value="abc"`)
	confere(t, "escala x", pedir(h, "GET", "/?valor=1&para=x", ""), 422, "escala invalida")
	w = pedir(h, "GET", "/?valor=%22%3E%3Cb%3E&para=f", "")
	if strings.Contains(w.Body.String(), "<b>") {
		t.Errorf("o texto do visitante virou marcacao")
	}
}

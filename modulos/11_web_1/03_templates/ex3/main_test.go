package main

import (
	"strings"
	"testing"
)

func TestSite(t *testing.T) {
	h := rotas()
	comuns := []string{`<link rel="stylesheet" href="/estatico/site.css">`, "<nav>", "<footer>Oficina do Go</footer>"}
	w := pedir(h, "GET", "/", "")
	confere(t, "GET /", w, 200, append(comuns, "<title>Inicio - Oficina</title>", `<a href="/" class="atual">Inicio</a>`, `<a href="/precos">Precos</a>`)...)
	w = pedir(h, "GET", "/precos", "")
	confere(t, "GET /precos", w, 200, append(comuns, "<title>Precos - Oficina</title>", `<a href="/precos" class="atual">Precos</a>`, `<a href="/">Inicio</a>`,
		"<li>Troca de oleo: R$ 120,00</li>", "<li>Alinhamento: R$ 89,90</li>")...)
	w = pedir(h, "GET", "/xyz", "")
	confere(t, "GET /xyz", w, 404, append(comuns, "<title>Nao encontrada - Oficina</title>", "<p>/xyz nao existe.</p>")...)
	if strings.Contains(w.Body.String(), `class="atual"`) {
		t.Errorf("na pagina de erro, nenhum link do menu e o atual")
	}
	w = pedir(h, "GET", "/estatico/site.css", "")
	confere(t, "GET /estatico/site.css", w, 200)
	if c := w.Header().Get("Content-Type"); !strings.HasPrefix(c, "text/css") {
		t.Errorf("o tipo do css e %q", c)
	}
}

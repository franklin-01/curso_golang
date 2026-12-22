package main

import (
	"strings"
	"testing"
)

func TestPerfil(t *testing.T) {
	h := rotas()
	confere(t, "completo", pedir(h, "GET", "/perfil?nome=Ana&site=https://go.dev&interesse=go&interesse=cafe", ""), 200,
		"<h1>Ana</h1>", `<a href="https://go.dev">site</a>`, "<p>2 interesse(s): go, cafe</p>")
	corpo := pedir(h, "GET", "/perfil?nome=Rui", "").Body.String()
	if strings.Contains(corpo, "<a ") || strings.Contains(corpo, "interesse(s)") {
		t.Errorf("sem site nem interesses, eles nao devem aparecer:\n%s", corpo)
	}
	confere(t, "sem nome", pedir(h, "GET", "/perfil", ""), 400, "falta o nome")
	corpo = pedir(h, "GET", "/perfil?nome=%3Cscript%3Ex()%3C/script%3E&site=javascript:alert(1)&interesse=%3Cb%3E", "").Body.String()
	for _, ruim := range []string{"<script>", "javascript:", "<b>"} {
		if strings.Contains(corpo, ruim) {
			t.Errorf("a pagina tem %q, que veio do visitante:\n%s", ruim, corpo)
		}
	}
}

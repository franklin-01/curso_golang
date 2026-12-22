package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPaginas(t *testing.T) {
	for url, texto := range map[string]string{
		"/": "HTML para &lt;todos&gt;", "/livros/1": "R$ 39,90", "/livros/2": "Sem resumo.", "/estatico/site.css": "sans-serif",
	} {
		w := httptest.NewRecorder()
		rotas().ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), texto) {
			t.Errorf("%s: veio %d, sem %q", url, w.Code, texto)
		}
	}
}

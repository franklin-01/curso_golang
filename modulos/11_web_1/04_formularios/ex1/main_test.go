package main

import (
	"strings"
	"sync"
	"testing"
)

func TestAssinar(t *testing.T) {
	h := rotas()
	w := pedir(h, "POST", "/assinar", "nome=++Ana+Lima+")
	confere(t, "POST /assinar", w, 303)
	if l := w.Header().Get("Location"); l != "/" {
		t.Errorf("o Location e %q; o certo e /", l)
	}
	confere(t, "GET /", pedir(h, "GET", "/", ""), 200, "<li>Ana Lima</li>")
	confere(t, "POST so com espacos", pedir(h, "POST", "/assinar", "nome=++"), 422, "informe o nome", "<li>Ana Lima</li>")
	confere(t, "POST sem o campo", pedir(h, "POST", "/assinar", ""), 422, "informe o nome")
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { pedir(h, "POST", "/assinar", "nome=x") })
	}
	wg.Wait()
	if n := strings.Count(pedir(h, "GET", "/", "").Body.String(), "<li>x</li>"); n != 50 {
		t.Errorf("de 50 assinaturas juntas, ficaram %d", n)
	}
}

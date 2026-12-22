package main

import (
	"sync"
	"testing"
)

func TestVisitas(t *testing.T) {
	h := novoServidor().rotas()
	confere(t, "/relatorio vazio", pedir(h, "GET", "/relatorio", ""), 200, "nenhuma visita")
	confere(t, "primeira visita", pedir(h, "GET", "/visitas/b", ""), 200, "/visitas/b: 1\n")
	confere(t, "segunda visita", pedir(h, "GET", "/visitas/b", ""), 200, "/visitas/b: 2\n")
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			pedir(h, "GET", "/visitas/a/x", "")
			pedir(h, "GET", "/relatorio", "")
		})
	}
	wg.Wait()
	if r := pedir(h, "GET", "/relatorio", "").Body.String(); r != "/visitas/a/x: 200\n/visitas/b: 2\n" {
		t.Errorf("o relatorio foi:\n%s", r)
	}
	confere(t, "outro servidor", pedir(novoServidor().rotas(), "GET", "/relatorio", ""), 200, "nenhuma visita")
}

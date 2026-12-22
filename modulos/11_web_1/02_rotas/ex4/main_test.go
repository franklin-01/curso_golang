package main

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestEncurtador(t *testing.T) {
	codigos := []string{"aa", "aa", "links", "bb"}
	h := novoServidor(func() string { c := codigos[0]; codigos = codigos[1:]; return c }).rotas()

	w := pedir(h, "POST", "/links", "https://go.dev/doc?a=1\n")
	confere(t, "o primeiro POST", w, 201, "aa")
	if l := w.Header().Get("Location"); l != "/aa" {
		t.Errorf("o Location e %q; o certo e /aa", l)
	}
	confere(t, "o mesmo endereco de novo", pedir(h, "POST", "/links", "https://go.dev/doc?a=1"), 200, "aa")
	confere(t, "um codigo repetido e trocado", pedir(h, "POST", "/links", "http://x.com"), 201, "bb")
	for _, ruim := range []string{"", "go.dev", "ftp://x.com", "javascript:alert(1)", "http://", "http://%zz"} {
		confere(t, fmt.Sprintf("POST de %q", ruim), pedir(h, "POST", "/links", ruim), 400, "endereco invalido")
	}
	for range 2 {
		w = pedir(h, "GET", "/aa", "")
		confere(t, "GET /aa", w, 302)
		if l := w.Header().Get("Location"); l != "https://go.dev/doc?a=1" {
			t.Errorf("GET /aa vai para %q", l)
		}
	}
	confere(t, "GET /links/aa", pedir(h, "GET", "/links/aa", ""), 200, "https://go.dev/doc?a=1 2")
	confere(t, "GET /links/bb", pedir(h, "GET", "/links/bb", ""), 200, "http://x.com 0")
	confere(t, "GET /zz", pedir(h, "GET", "/zz", ""), 404)
	confere(t, "DELETE /links/aa", pedir(h, "DELETE", "/links/aa", ""), 204)
	confere(t, "DELETE de novo", pedir(h, "DELETE", "/links/aa", ""), 404)
	confere(t, "GET do apagado", pedir(h, "GET", "/aa", ""), 404)
	codigos = []string{"cc"}
	confere(t, "criar de novo depois de apagar", pedir(h, "POST", "/links", "https://go.dev/doc?a=1"), 201, "cc")
}

func TestAoMesmoTempo(t *testing.T) {
	n := 0
	h := novoServidor(func() string { n++; return fmt.Sprint("c", n) }).rotas()
	var wg sync.WaitGroup
	respostas := make([]string, 50)
	for i := range respostas {
		wg.Go(func() {
			respostas[i] = strings.TrimSpace(pedir(h, "POST", "/links", "http://x.com").Body.String())
			pedir(h, "GET", "/"+respostas[i], "")
		})
	}
	wg.Wait()
	for _, r := range respostas {
		if r != respostas[0] {
			t.Fatalf("o mesmo endereco recebeu dois codigos: %s e %s", r, respostas[0])
		}
	}
	confere(t, "os usos", pedir(h, "GET", "/links/"+respostas[0], ""), 200, "http://x.com 50")
}

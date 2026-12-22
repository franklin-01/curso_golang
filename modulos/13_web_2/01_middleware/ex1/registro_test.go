package registro

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRegistrar(t *testing.T) {
	var hora time.Time
	agora := func() time.Time { return hora }
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livros", func(w http.ResponseWriter, r *http.Request) {
		hora = hora.Add(12*time.Millisecond + 300*time.Microsecond)
		fmt.Fprint(w, "ola ")
		fmt.Fprint(w, "mundo")
	})
	mux.HandleFunc("POST /livros", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	mux.HandleFunc("GET /nada", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("GET /flush", func(w http.ResponseWriter, r *http.Request) {
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Errorf("o ResponseController nao achou o original: %v. Falta o Unwrap?", err)
		}
	})
	for _, c := range []struct{ metodo, url, linha string }{
		{"GET", "/livros?busca=go", "GET /livros?busca=go 200 9 bytes 12ms\n"},
		{"POST", "/livros", "POST /livros 201 0 bytes 0s\n"},
		{"GET", "/nada", "GET /nada 200 0 bytes 0s\n"},
		{"GET", "/x", "GET /x 404 19 bytes 0s\n"},
		{"GET", "/flush", "GET /flush 200 0 bytes 0s\n"},
	} {
		var saida strings.Builder
		w := pedir(Registrar(&saida, agora, mux), c.metodo, c.url, "")
		if saida.String() != c.linha {
			t.Errorf("%s %s registrou %q; o certo e %q", c.metodo, c.url, saida.String(), c.linha)
		}
		if c.url == "/livros?busca=go" && w.Body.String() != "ola mundo" {
			t.Errorf("a resposta mudou para %q", w.Body.String())
		}
	}
}

func TestJuntos(t *testing.T) {
	var saida strings.Builder
	h := Registrar(&saida, time.Now, http.NotFoundHandler())
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { pedir(h, "GET", "/", "") })
	}
	wg.Wait()
	if n := strings.Count(saida.String(), "GET / 404 19 bytes"); n != 50 {
		t.Errorf("50 pedidos ao mesmo tempo deixaram %d linhas certas", n)
	}
}

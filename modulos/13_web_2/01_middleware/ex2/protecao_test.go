package protecao

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"testing"
)

func TestID(t *testing.T) {
	n := 0
	novo := func() string { n++; return fmt.Sprint("n", n) }
	h := ComID(novo, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "pedido %s.", ID(r.Context()))
	}))
	for i := 1; i <= 2; i++ {
		w := pedir(h, "GET", "/", "", "X-Request-ID: do-cliente")
		confere(t, "GET /", w, 200, fmt.Sprintf("pedido n%d.", i))
		if s := w.Header().Get("X-Request-ID"); s != fmt.Sprint("n", i) {
			t.Errorf("o X-Request-ID do pedido %d e %q", i, s)
		}
	}
	if s := ID(context.Background()); s != "" {
		t.Errorf("ID de um contexto vazio devolveu %q", s)
	}
}

func TestRecuperar(t *testing.T) {
	var saida strings.Builder
	mux := http.NewServeMux()
	mux.HandleFunc("GET /certo", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, "certo")
	})
	mux.HandleFunc("GET /indice", func(w http.ResponseWriter, r *http.Request) {
		var lista []int
		fmt.Fprint(w, lista[5])
	})
	mux.HandleFunc("GET /meio", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "comecou")
		panic("no meio")
	})
	mux.HandleFunc("GET /desistir", func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) })
	h := ComID(func() string { return "abc" }, Recuperar(log.New(&saida, "", 0), mux))

	confere(t, "GET /certo", pedir(h, "GET", "/certo", ""), 202, "certo")
	if saida.String() != "" {
		t.Errorf("sem panic, foi registrado %q", saida.String())
	}
	w := pedir(h, "GET", "/indice", "")
	confere(t, "GET /indice", w, 500, "erro interno (pedido abc)")
	if strings.Contains(w.Body.String(), "index") {
		t.Errorf("a resposta mostra detalhes do erro: %s", w.Body)
	}
	if s := saida.String(); !strings.HasPrefix(s, "panic no pedido abc: runtime error: index out of range [5] with length 0") || !strings.Contains(s, "goroutine") {
		t.Errorf("o registro foi:\n%s", s)
	}
	saida.Reset()
	w = pedir(h, "GET", "/meio", "")
	if w.Body.String() != "comecou" || !strings.Contains(saida.String(), "no meio") {
		t.Errorf("com o panic no meio, a resposta foi %q, e o registro, %q", w.Body, saida.String())
	}
	saida.Reset()
	defer func() {
		if e := recover(); e != http.ErrAbortHandler || saida.String() != "" {
			t.Errorf("o ErrAbortHandler virou %v, com o registro %q", e, saida.String())
		}
	}()
	pedir(h, "GET", "/desistir", "")
}

package cache_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cache"
)

type bancada struct {
	t     *testing.T
	h     http.Handler
	hora  time.Time
	feito int // quantas vezes o handler trabalhou
}

func nova(t *testing.T, maximo int) *bancada {
	b := &bancada{t: t, hora: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	c := cache.Novo(time.Minute, maximo, func() time.Time { return b.hora })
	b.h = c.Guardar(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.feito++
		w.Header().Set("X-Meu", "sim")
		switch r.URL.Path {
		case "/erro":
			w.WriteHeader(http.StatusInternalServerError)
		case "/cookie":
			w.Header().Set("Set-Cookie", "a=b")
		case "/nostore":
			w.Header().Set("Cache-Control", "no-store")
		}
		fmt.Fprint(w, r.URL.RequestURI())
	}))
	return b
}

// pedir confere a resposta e se o handler trabalhou.
func (b *bancada) pedir(metodo, url string, trabalha bool, cabecalhos ...string) {
	b.t.Helper()
	antes := b.feito
	r := httptest.NewRequest(metodo, url, nil)
	for _, nome := range cabecalhos {
		r.Header.Set(nome, "x")
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	if (b.feito > antes) != trabalha {
		b.t.Errorf("%s %s: o handler trabalhou = %v; esperado %v", metodo, url, b.feito > antes, trabalha)
	}
	if w.Body.String() != url || w.Header().Get("X-Meu") != "sim" {
		b.t.Errorf("%s %s: veio %q, com os cabecalhos %v", metodo, url, w.Body, w.Header())
	}
}

func TestUsaACopia(t *testing.T) {
	b := nova(t, 9)
	b.pedir("GET", "/a", true)
	b.pedir("GET", "/a", false)
}

func TestVence(t *testing.T) {
	b := nova(t, 9)
	b.pedir("GET", "/a", true)
	b.hora = b.hora.Add(time.Minute)
	b.pedir("GET", "/a", true)
}

func TestEnderecoCompleto(t *testing.T) {
	b := nova(t, 9)
	b.pedir("GET", "/a?x=1", true)
	b.pedir("GET", "/a?x=2", true)
}

func TestPessoal(t *testing.T) {
	for _, nome := range []string{"Cookie", "Authorization"} {
		b := nova(t, 9)
		b.pedir("GET", "/a", true, nome)
		b.pedir("GET", "/a", true)
		b.pedir("GET", "/a", true, nome)
	}
}

func TestNaoGuarda(t *testing.T) {
	b := nova(t, 9)
	for _, url := range []string{"/erro", "/cookie", "/nostore"} {
		b.pedir("GET", url, true)
		b.pedir("GET", url, true)
	}
}

func TestPostLimpa(t *testing.T) {
	b := nova(t, 9)
	b.pedir("GET", "/a", true)
	b.pedir("POST", "/a", true)
	b.pedir("GET", "/a", true)
}

func TestPostComErroNaoLimpa(t *testing.T) {
	b := nova(t, 9)
	b.pedir("GET", "/a", true)
	b.pedir("POST", "/erro", true)
	b.pedir("HEAD", "/a", true)
	b.pedir("GET", "/a", false)
}

func TestMaximo(t *testing.T) {
	b := nova(t, 2)
	b.pedir("GET", "/a", true)
	b.pedir("GET", "/b", true)
	b.pedir("GET", "/c", true)
	b.pedir("GET", "/b", false)
	b.pedir("GET", "/a", true)
}

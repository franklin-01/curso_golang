package cache_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"cache"
)

func TestCorretor(t *testing.T) {
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	n := 0
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{p}", func(w http.ResponseWriter, r *http.Request) {
		n++
		w.Header().Set("Content-Type", "text/x-teste")
		switch r.PathValue("p") {
		case "cookie":
			http.SetCookie(w, &http.Cookie{Name: "a", Value: "b"})
		case "nostore":
			w.Header().Set("Cache-Control", "no-store")
		case "erro":
			w.WriteHeader(500)
		}
		fmt.Fprint(w, "resposta ")
		fmt.Fprint(w, n)
	})
	mux.HandleFunc("POST /certo", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(303) })
	mux.HandleFunc("POST /errado", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(422) })
	h := cache.Novo(time.Minute, 2, func() time.Time { return hora }).Guardar(mux)
	ver := func(url, xcache string, status int, corpo string, cabecalhos ...string) {
		t.Helper()
		w := pedir(h, "GET", url, "", cabecalhos...)
		confere(t, "GET "+url, w, status)
		if w.Body.String() != corpo || w.Header().Get("X-Cache") != xcache || w.Header().Get("Content-Type") != "text/x-teste" {
			t.Errorf("GET %s %v: veio %q, com X-Cache %q e tipo %q; o certo e %q, com %q", url, cabecalhos, w.Body, w.Header().Get("X-Cache"), w.Header().Get("Content-Type"), corpo, xcache)
		}
	}
	ver("/a", "MISS", 200, "resposta 1")
	hora = hora.Add(59 * time.Second)
	ver("/a", "HIT", 200, "resposta 1")
	ver("/a?x=1", "MISS", 200, "resposta 2")
	ver("/a", "", 200, "resposta 3", "Cookie: a=b")
	ver("/a", "", 200, "resposta 4", "Authorization: x")
	ver("/a", "HIT", 200, "resposta 1")
	hora = hora.Add(time.Second)
	ver("/a", "MISS", 200, "resposta 5")
	ver("/b", "MISS", 200, "resposta 6") // tira /a?x=1
	ver("/a", "HIT", 200, "resposta 5")
	ver("/a?x=1", "MISS", 200, "resposta 7") // tira /a ou /b
	pedir(h, "POST", "/errado", "")
	ver("/a?x=1", "HIT", 200, "resposta 7")
	pedir(h, "HEAD", "/a", "")
	ver("/a?x=1", "HIT", 200, "resposta 7")
	pedir(h, "POST", "/certo", "")
	n = 100
	ver("/a?x=1", "MISS", 200, "resposta 101")
	for i, u := range []string{"/cookie", "/nostore", "/erro"} {
		status := 200
		if u == "/erro" {
			status = 500
		}
		ver(u, "MISS", status, fmt.Sprint("resposta ", 102+2*i))
		ver(u, "MISS", status, fmt.Sprint("resposta ", 103+2*i))
	}
	ver("/a?x=1", "HIT", 200, "resposta 101")
	ver("/c", "MISS", 200, "resposta 108", "Cookie:")
}

func TestCorretorJuntos(t *testing.T) {
	h := cache.Novo(time.Minute, 3, time.Now).Guardar(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.URL.Path) }))
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			u := fmt.Sprint("/", i%5)
			if s := pedir(h, "GET", u, "").Body.String(); s != u {
				t.Errorf("GET %s ao mesmo tempo que outros respondeu %q", u, s)
			}
			if i%10 == 0 {
				pedir(h, "DELETE", "/x", "")
			}
		})
	}
	wg.Wait()
}

package medidor

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMedidor(t *testing.T) {
	var hora time.Time
	m := Novo(func() time.Time { return hora })
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livros/{id}", func(w http.ResponseWriter, r *http.Request) {
		var n int
		fmt.Sscan(r.PathValue("id"), &n)
		hora = hora.Add(time.Duration(n) * time.Millisecond)
		if n == 30 {
			w.WriteHeader(503)
		}
	})
	mux.HandleFunc("POST /livros", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(422) })
	mux.HandleFunc("GET /a", func(w http.ResponseWriter, r *http.Request) { hora = hora.Add(5 * time.Millisecond); panic("ops") })
	h := m.Medir(mux)
	confere(t, "relatorio vazio", pedir(m, "GET", "/", ""), 200)
	for _, u := range []string{"/livros/10", "/livros/20", "/livros/30", "/x1", "/x2"} {
		pedir(h, "GET", u, "")
	}
	pedir(h, "POST", "/livros", "")
	func() {
		defer func() {
			if e := recover(); e != "ops" {
				t.Errorf("o panic virou %v; o certo e continuar subindo", e)
			}
		}()
		pedir(h, "GET", "/a", "")
	}()
	w := pedir(m, "GET", "/", "")
	certo := `GET /livros/{id} pedidos=3 erros=1 media=20ms maior=30ms
GET /a pedidos=1 erros=1 media=5ms maior=5ms
(sem rota) pedidos=2 erros=0 media=0s maior=0s
POST /livros pedidos=1 erros=0 media=0s maior=0s
`
	if s := w.Body.String(); s != certo {
		t.Errorf("o relatorio foi:\n%s\no certo e:\n%s", s, certo)
	}
	if s := w.Header().Get("Content-Type"); !strings.HasPrefix(s, "text/plain") {
		t.Errorf("o Content-Type do relatorio e %q", s)
	}
}

func TestJuntos(t *testing.T) {
	m := Novo(time.Now)
	h := m.Medir(http.NotFoundHandler())
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { pedir(h, "GET", "/", ""); pedir(m, "GET", "/", "") })
	}
	wg.Wait()
	confere(t, "relatorio", pedir(m, "GET", "/", ""), 200, "(sem rota) pedidos=100 ")
}

package metricas

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func ler(m *Metricas) (string, http.Header) {
	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest("GET", "/metricas", nil))
	return w.Body.String(), w.Header()
}

func TestNumeros(t *testing.T) {
	hora := time.Unix(1000, 0)
	m := Novas(func() time.Time { return hora })
	durante := ""
	mux := http.NewServeMux()
	mux.HandleFunc("GET /b", func(w http.ResponseWriter, r *http.Request) {
		hora = hora.Add(250 * time.Millisecond)
		durante, _ = ler(m)
		io.WriteString(w, "oi")
	})
	mux.HandleFunc("POST /a", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201); w.WriteHeader(204) })
	mux.HandleFunc("GET /falha", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 500) })
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) { hora = hora.Add(time.Second); panic("ai") })
	mux.HandleFunc("GET /vazio", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc(`GET /x"y\z`, func(w http.ResponseWriter, r *http.Request) {})
	h := m.Medir(mux)
	pedir := func(metodo, url string) {
		defer func() {
			if v := recover(); (v != nil) != (url == "/panic") {
				t.Errorf("%s: o panic seguiu adiante = %v", url, v != nil)
			}
		}()
		r := httptest.NewRequest(metodo, "/", nil)
		r.URL.Path = url
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
	if s, c := ler(m); s != "pedidos_em_andamento 0\n" || c.Get("Content-Type") != "text/plain; version=0.0.4; charset=utf-8" {
		t.Errorf("no comeco, veio %q, com %v", s, c)
	}
	for _, u := range []string{"/b", "/b", "/b", "/falha", "/panic", "/vazio", "/nada", "/outro/nada", `/x"y\z`} {
		pedir("GET", u)
	}
	pedir("POST", "/a")
	certo := `pedidos_em_andamento 0
pedidos_total{rota="GET /b",status="200"} 3
pedidos_total{rota="GET /falha",status="500"} 1
pedidos_total{rota="GET /panic",status="500"} 1
pedidos_total{rota="GET /vazio",status="200"} 1
pedidos_total{rota="GET /x\"y\\z",status="200"} 1
pedidos_total{rota="POST /a",status="201"} 1
pedidos_total{rota="outras",status="404"} 2
pedidos_segundos_soma{rota="GET /b"} 0.75
pedidos_segundos_soma{rota="GET /falha"} 0
pedidos_segundos_soma{rota="GET /panic"} 1
pedidos_segundos_soma{rota="GET /vazio"} 0
pedidos_segundos_soma{rota="GET /x\"y\\z"} 0
pedidos_segundos_soma{rota="POST /a"} 0
pedidos_segundos_soma{rota="outras"} 0
`
	if s, _ := ler(m); s != certo {
		t.Errorf("veio\n%s\no certo e\n%s", s, certo)
	}
	if !strings.HasPrefix(durante, "pedidos_em_andamento 1\n") || !strings.Contains(durante, `{rota="GET /b",status="200"} 2`) {
		t.Errorf("durante o terceiro pedido, veio\n%s", durante)
	}
}

func TestJuntos(t *testing.T) {
	m := Novas(time.Now)
	h := m.Medir(http.NotFoundHandler())
	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() {
			for range 30 {
				h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
				ler(m)
			}
		})
	}
	wg.Wait()
	if s, _ := ler(m); !strings.Contains(s, `pedidos_total{rota="outras",status="404"} 900`+"\n") || !strings.Contains(s, "andamento 0\n") {
		t.Errorf("depois de 900 pedidos juntos, veio\n%s", s)
	}
}

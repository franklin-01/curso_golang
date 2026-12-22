package pedidos

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type linha struct {
	Level, Msg, Pedido, Metodo, Rota, Caminho, Valor string
	Status, Bytes, Ms                                *int
	Extra                                            int
}

func executar(t *testing.T, codigo, metodo, url string) (*httptest.ResponseRecorder, []linha, string) {
	t.Helper()
	var b strings.Builder
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livros/{id}", func(w http.ResponseWriter, r *http.Request) {
		Logger(r.Context()).Info("buscando", "extra", 7)
		time.Sleep(5 * time.Millisecond)
		io.WriteString(w, "abc")
		io.WriteString(w, "de")
	})
	mux.HandleFunc("POST /livros", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201); w.WriteHeader(500) })
	mux.HandleFunc("GET /ruim", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", 503) })
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) { panic("ai") })
	mux.HandleFunc("GET /tarde", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(202); panic("ai") })
	mux.HandleFunc("GET /aborta", func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) })
	mux.HandleFunc("GET /flush", func(w http.ResponseWriter, r *http.Request) {
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Errorf("o Flush devolveu %v", err)
		}
	})
	r := httptest.NewRequest(metodo, url, nil)
	if codigo != "" {
		r.Header.Set("X-Request-ID", codigo)
	}
	w := httptest.NewRecorder()
	Registrar(slog.New(slog.NewJSONHandler(&b, nil)), mux).ServeHTTP(w, r)
	var linhas []linha
	d := json.NewDecoder(strings.NewReader(b.String()))
	for d.More() {
		var l linha
		if err := d.Decode(&l); err != nil {
			t.Fatal(err)
		}
		linhas = append(linhas, l)
	}
	return w, linhas, b.String()
}

func TestLinhas(t *testing.T) {
	for _, c := range []struct {
		metodo, url, rota, nivel string
		status, bytes, linhas    int
	}{
		{"GET", "/livros/7?token=segredo", "GET /livros/{id}", "INFO", 200, 5, 2},
		{"POST", "/livros", "POST /livros", "INFO", 201, 0, 1},
		{"GET", "/nada", "", "INFO", 404, 19, 1},
		{"GET", "/ruim", "GET /ruim", "ERROR", 503, 2, 1},
		{"GET", "/panic", "GET /panic", "ERROR", 500, -1, 2},
		{"GET", "/tarde", "GET /tarde", "INFO", 202, 0, 2},
		{"GET", "/flush", "GET /flush", "INFO", 200, 0, 1},
	} {
		w, linhas, texto := executar(t, "", c.metodo, c.url)
		if len(linhas) != c.linhas {
			t.Errorf("%s %s escreveu %d linhas; o certo e %d:\n%s", c.metodo, c.url, len(linhas), c.linhas, texto)
			continue
		}
		u := linhas[len(linhas)-1]
		caminho, _, _ := strings.Cut(c.url, "?")
		if u.Msg != "pedido" || u.Metodo != c.metodo || u.Rota != c.rota || u.Caminho != caminho || u.Level != c.nivel || u.Status == nil || *u.Status != c.status || u.Bytes == nil || c.bytes >= 0 && *u.Bytes != c.bytes || u.Ms == nil || w.Code != c.status {
			t.Errorf("%s %s, com status %d, escreveu\n%s", c.metodo, c.url, w.Code, texto)
		}
		if strings.Contains(texto, "segredo") {
			t.Errorf("a parte ?... foi parar no registro")
		}
		codigo := w.Header().Get("X-Request-ID")
		for _, l := range linhas {
			if l.Pedido != codigo || len(codigo) < 10 {
				t.Errorf("%s %s: o codigo na resposta e %q, e na linha %q, %q", c.metodo, c.url, codigo, l.Msg, l.Pedido)
			}
		}
	}
	_, linhas, texto := executar(t, "", "GET", "/livros/1")
	if len(linhas) == 2 && (linhas[0].Extra != 7 || *linhas[1].Ms < 4 || *linhas[1].Ms > 2000) {
		t.Errorf("as linhas foram\n%s", texto)
	}
	_, linhas, texto = executar(t, "", "GET", "/panic")
	if len(linhas) == 2 && (linhas[0].Msg != "panic" || linhas[0].Level != "ERROR" || linhas[0].Valor != "ai") {
		t.Errorf("com um panic, as linhas foram\n%s", texto)
	}
}

func TestCodigo(t *testing.T) {
	for codigo, vale := range map[string]bool{"abc-1_Z": true, strings.Repeat("a", 64): true, strings.Repeat("a", 65): false, "a b": false, "ã": false, "<x>": false, "a\nb": false} {
		w, _, _ := executar(t, codigo, "GET", "/livros/1")
		if s := w.Header().Get("X-Request-ID"); (s == codigo) != vale || s == "" {
			t.Errorf("com o codigo %q, a resposta trouxe %q", codigo, s)
		}
	}
	a, _, _ := executar(t, "", "GET", "/livros/1")
	b, _, _ := executar(t, "", "GET", "/livros/1")
	if a.Header().Get("X-Request-ID") == b.Header().Get("X-Request-ID") {
		t.Errorf("dois pedidos tiveram o mesmo codigo")
	}
}

func TestForaEAborta(t *testing.T) {
	if Logger(t.Context()) != slog.Default() {
		t.Errorf("fora de um pedido, Logger nao devolveu o slog.Default()")
	}
	defer func() {
		if v := recover(); v != http.ErrAbortHandler {
			t.Errorf("o http.ErrAbortHandler nao seguiu adiante: %v", v)
		}
	}()
	executar(t, "", "GET", "/aborta")
}

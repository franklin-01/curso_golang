package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pedir(h http.Handler, metodo, url, corpo string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(metodo, url, strings.NewReader(corpo)))
	return w
}

func TestCarregar(t *testing.T) {
	c, err := carregar(func(n string) string { return map[string]string{"AVISOS_ARQUIVO": "x"}[n] })
	if err != nil || c != (config{"localhost:8080", "x", 100 * time.Millisecond, 0, 100}) {
		t.Errorf("carregar = %+v, %v", c, err)
	}
}

func TestCarregarComErros(t *testing.T) {
	_, err := carregar(func(n string) string {
		return map[string]string{"AVISOS_DEMORA": "x", "AVISOS_FILA": "0", "AVISOS_ESPERA": "-1s"}[n]
	})
	for _, nome := range []string{"AVISOS_ARQUIVO", "AVISOS_DEMORA", "AVISOS_FILA", "AVISOS_ESPERA"} {
		if err == nil || !strings.Contains(err.Error(), nome) {
			t.Errorf("o erro nao fala de %s: %v", nome, err)
		}
	}
}

func TestCorpoErrado(t *testing.T) {
	a := novaAPI(novaFila(io.Discard, 1, 0))
	for corpo, status := range map[string]int{"": 400, "{": 400, `{"para":"a"}`: 422, `{"texto":"a"}`: 422} {
		if w := pedir(a, "POST", "/avisos", corpo); w.Code != status {
			t.Errorf("com %q, veio %d; esperado %d", corpo, w.Code, status)
		}
	}
}

func TestFilaCheia(t *testing.T) {
	a := novaAPI(novaFila(io.Discard, 1, 0)) // ninguem envia
	if w := pedir(a, "POST", "/avisos", `{"para":"a","texto":"b"}`); w.Code != 202 {
		t.Errorf("o primeiro deu %d", w.Code)
	}
	w := pedir(a, "POST", "/avisos", `{"para":"a","texto":"b"}`)
	if w.Code != 503 || w.Header().Get("Retry-After") == "" {
		t.Errorf("com a fila cheia, veio %d, %v", w.Code, w.Header())
	}
	if s := pedir(a, "GET", "/metricas", "").Body.String(); s != "avisos_na_fila 1\navisos_enviados 0\n" {
		t.Errorf("as metricas sao %q", s)
	}
}

func TestPronto(t *testing.T) {
	a := novaAPI(novaFila(io.Discard, 1, 0))
	if w := pedir(a, "GET", "/pronto", ""); w.Code != 200 {
		t.Errorf("veio %d", w.Code)
	}
	a.encerrando.Store(true)
	if w := pedir(a, "GET", "/pronto", ""); w.Code != 503 {
		t.Errorf("encerrando, veio %d", w.Code)
	}
	if w := pedir(a, "GET", "/vivo", ""); w.Code != 200 {
		t.Errorf("encerrando, /vivo deu %d", w.Code)
	}
}

func TestEnviaTudoAntesDeSair(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "enviados")
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	fim := make(chan error, 1)
	go func() {
		fim <- executar(ctx, config{arquivo: arquivo, demora: 20 * time.Millisecond, fila: 10}, l)
	}()
	for range 8 {
		resp, err := http.Post("http://"+l.Addr().String()+"/avisos", "application/json", strings.NewReader(`{"para":"a","texto":"b"}`))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	cancel()
	if err := <-fim; err != nil {
		t.Errorf("executar = %v", err)
	}
	b, err := os.ReadFile(arquivo)
	if err != nil || strings.Count(string(b), "\n") != 8 || !strings.HasSuffix(string(b), `{"id":8,"para":"a","texto":"b"}`+"\n") {
		t.Errorf("foram enviados\n%s%v", b, err)
	}
}

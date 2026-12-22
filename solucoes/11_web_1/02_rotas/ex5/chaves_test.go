package chaves_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"chaves"
)

type passo struct {
	pedido    string // metodo e caminho
	corpo     string
	cabecalho string // Nome: valor
	status    int
	resposta  string
	etag      string
}

func executar(t *testing.T, h http.Handler, passos ...passo) {
	t.Helper()
	for i, p := range passos {
		metodo, caminho, _ := strings.Cut(p.pedido, " ")
		r := httptest.NewRequest(metodo, caminho, strings.NewReader(p.corpo))
		if nome, valor, ok := strings.Cut(p.cabecalho, ": "); ok {
			r.Header.Set(nome, valor)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != p.status {
			t.Errorf("passo %d (%s): status %d; esperado %d", i+1, p.pedido, w.Code, p.status)
		}
		if p.status == 200 && w.Body.String() != p.resposta {
			t.Errorf("passo %d (%s): veio %q; esperado %q", i+1, p.pedido, w.Body.String(), p.resposta)
		}
		if p.etag != "" && w.Header().Get("ETag") != p.etag {
			t.Errorf("passo %d (%s): ETag %s; esperado %s", i+1, p.pedido, w.Header().Get("ETag"), p.etag)
		}
	}
}

func TestGravarELer(t *testing.T) {
	executar(t, chaves.Novo(),
		passo{pedido: "GET /chaves/a", status: 404},
		passo{pedido: "PUT /chaves/a", corpo: "um", status: 201, etag: `"1"`},
		passo{pedido: "GET /chaves/a", status: 200, resposta: "um", etag: `"1"`},
		passo{pedido: "PUT /chaves/a", corpo: "dois", status: 204, etag: `"2"`},
		passo{pedido: "GET /chaves/a", status: 200, resposta: "dois", etag: `"2"`},
	)
}

func TestListar(t *testing.T) {
	executar(t, chaves.Novo(),
		passo{pedido: "PUT /chaves/c/b", status: 201},
		passo{pedido: "PUT /chaves/a", status: 201},
		passo{pedido: "PUT /chaves/c/a", status: 201},
		passo{pedido: "GET /chaves", status: 200, resposta: "a\nc/a\nc/b\n"},
		passo{pedido: "GET /chaves?prefixo=c/", status: 200, resposta: "c/a\nc/b\n"},
	)
}

func TestApagar(t *testing.T) {
	executar(t, chaves.Novo(),
		passo{pedido: "PUT /chaves/a", corpo: "x", status: 201},
		passo{pedido: "DELETE /chaves/a", status: 204},
		passo{pedido: "DELETE /chaves/a", status: 404},
		passo{pedido: "GET /chaves/a", status: 404},
		passo{pedido: "GET /chaves", status: 200},
	)
}

func TestVersaoSobreviveAoApagar(t *testing.T) {
	executar(t, chaves.Novo(),
		passo{pedido: "PUT /chaves/a", status: 201, etag: `"1"`},
		passo{pedido: "DELETE /chaves/a", status: 204},
		passo{pedido: "PUT /chaves/a", status: 201, etag: `"2"`},
	)
}

func TestIfMatch(t *testing.T) {
	executar(t, chaves.Novo(),
		passo{pedido: "PUT /chaves/a", corpo: "x", cabecalho: `If-Match: "1"`, status: 412},
		passo{pedido: "PUT /chaves/a", corpo: "um", status: 201},
		passo{pedido: "PUT /chaves/a", corpo: "dois", cabecalho: `If-Match: "1"`, status: 204},
		passo{pedido: "PUT /chaves/a", corpo: "tres", cabecalho: `If-Match: "1"`, status: 412},
		passo{pedido: "DELETE /chaves/a", cabecalho: `If-Match: "1"`, status: 412},
		passo{pedido: "GET /chaves/a", status: 200, resposta: "dois"},
	)
}

func TestIfNoneMatch(t *testing.T) {
	executar(t, chaves.Novo(),
		passo{pedido: "PUT /chaves/a", corpo: "um", status: 201},
		passo{pedido: "GET /chaves/a", cabecalho: `If-None-Match: "1"`, status: 304},
		passo{pedido: "GET /chaves/a", cabecalho: `If-None-Match: "9"`, status: 200, resposta: "um"},
	)
}

func TestTamanho(t *testing.T) {
	executar(t, chaves.Novo(),
		passo{pedido: "PUT /chaves/a", corpo: strings.Repeat("x", 1000), status: 201},
		passo{pedido: "PUT /chaves/b", corpo: strings.Repeat("x", 1001), status: 413},
		passo{pedido: "GET /chaves/b", status: 404},
	)
}

func TestChaveVazia(t *testing.T) {
	executar(t, chaves.Novo(), passo{pedido: "PUT /chaves/", corpo: "x", status: 400})
}

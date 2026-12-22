package paginas_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"paginas"
)

type corpo struct {
	io.ReadCloser
	abertos *int
}

func (c corpo) Close() error { *c.abertos--; return c.ReadCloser.Close() }

type transporte struct{ abertos int }

func (x *transporte) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		x.abertos++
		resp.Body = corpo{resp.Body, &x.abertos}
	}
	return resp, err
}

func TestCorretor(t *testing.T) {
	respostas := map[string]string{
		"":  `{"itens":[{"id":1,"nome":"a","preco":10},{"id":2,"nome":"b","preco":20}],"proximo":2}`,
		"2": `{"itens":[],"proximo":4}`,
		"4": `{"itens":[{"id":5,"nome":"e","preco":50}]}`,
	}
	var pedidos []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos = append(pedidos, r.URL.String())
		s := respostas[r.URL.Query().Get("depois")]
		if s == "503" {
			w.WriteHeader(503)
			s = `{"itens":[]}`
		}
		io.WriteString(w, s)
	}))
	defer srv.Close()
	x := &transporte{}
	c := paginas.Cliente{HTTP: &http.Client{Transport: x}, Base: srv.URL, Limite: 2}
	ver := func(nome string, ctx context.Context, maximo int, certo string, falha bool, quantos int) error {
		t.Helper()
		pedidos = nil
		s, n := "", 0
		var erro error
		for p, err := range c.Produtos(ctx) {
			if x.abertos != 0 {
				t.Errorf("%s: o corpo da resposta ainda esta aberto durante o for", nome)
			}
			if erro != nil {
				t.Errorf("%s: a sequencia continuou depois do erro", nome)
			}
			if erro = err; err != nil {
				if p != (paginas.Produto{}) {
					t.Errorf("%s: o erro veio com o produto %+v", nome, p)
				}
				continue
			}
			s += fmt.Sprint(p.ID, p.Nome, p.Preco, " ")
			if n++; n == maximo {
				break
			}
		}
		if s != certo || (erro != nil) != falha || len(pedidos) != quantos {
			t.Errorf("%s: vieram %q, com o erro %v e %d pedidos; o certo e %q, com erro = %v e %d pedidos", nome, s, erro, len(pedidos), certo, falha, quantos)
		}
		return erro
	}
	ctx := context.Background()
	ver("tudo", ctx, 99, "1a10 2b20 5e50 ", false, 3)
	if s := strings.Join(pedidos, " "); s != "/produtos?limite=2 /produtos?depois=2&limite=2 /produtos?depois=4&limite=2" && s != "/produtos?limite=2 /produtos?limite=2&depois=2 /produtos?limite=2&depois=4" {
		t.Errorf("os pedidos foram %s", s)
	}
	ver("break no primeiro", ctx, 1, "1a10 ", false, 1)
	ver("break no fim da pagina", ctx, 2, "1a10 2b20 ", false, 1)
	for _, ruim := range []string{"503", `{"itens":`, `{"itens":[],"proximo":2}`, `{"itens":[],"proximo":1}`} {
		respostas["2"] = ruim
		ver("a segunda pagina com "+ruim, ctx, 99, "1a10 2b20 ", true, 2)
	}
	cancelado, cancel := context.WithCancel(ctx)
	cancel()
	if err := ver("contexto cancelado", cancelado, 99, "", true, 0); !errors.Is(err, context.Canceled) {
		t.Errorf("com o contexto cancelado, o erro foi %v", err)
	}
}

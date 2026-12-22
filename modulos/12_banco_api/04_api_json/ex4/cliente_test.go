package cliente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type corpo struct {
	io.ReadCloser
	fechados *int
}

func (c corpo) Close() error { *c.fechados++; return c.ReadCloser.Close() }

type espiao struct{ pedidos, fechados int }

func (e *espiao) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		e.pedidos++
		resp.Body = corpo{resp.Body, &e.fechados}
	}
	return resp, err
}

func TestCliente(t *testing.T) {
	var visto, dados string
	status, resposta := 200, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		visto, dados = r.Method+" "+r.URL.String(), string(b)
		if len(b) > 0 && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			t.Errorf("%s: o Content-Type e %q", visto, r.Header.Get("Content-Type"))
		}
		w.WriteHeader(status)
		fmt.Fprint(w, resposta)
	}))
	defer srv.Close()
	e := &espiao{}
	c := Novo(srv.URL+"/", &http.Client{Transport: e})
	ctx := context.Background()
	foi := func(certo string) {
		t.Helper()
		if visto != certo {
			t.Errorf("o pedido foi %q; o certo e %q", visto, certo)
		}
	}

	status, resposta = 201, `{"id":3,"nome":"Ana","email":"a@x","fones":["9"]}`
	ct, err := c.Criar(ctx, "Ana \"A\"", "a@x")
	if fmt.Sprint(ct) != "{3 Ana a@x [9]}" || err != nil {
		t.Errorf("Criar devolveu %v e %v", ct, err)
	}
	foi("POST /contatos")
	var m map[string]any
	if json.Unmarshal([]byte(dados), &m); m["nome"] != `Ana "A"` || m["email"] != "a@x" || len(m) != 2 {
		t.Errorf("Criar mandou %s", dados)
	}
	status = 200
	if ct, err := c.Ver(ctx, 3); ct.ID != 3 || err != nil {
		t.Errorf("Ver devolveu %v e %v", ct, err)
	}
	foi("GET /contatos/3")
	resposta = `{"itens":[{"id":1},{"id":2}],"total":2}`
	if l, err := c.Listar(ctx, "a&b c"); len(l) != 2 || err != nil {
		t.Errorf("Listar devolveu %v e %v", l, err)
	}
	foi("GET /contatos?busca=a%26b+c")
	status, resposta = 204, ""
	if err := c.Apagar(ctx, 3); err != nil {
		t.Errorf("Apagar devolveu %v", err)
	}
	foi("DELETE /contatos/3")

	status, resposta = 404, `{"erro":"nada"}`
	if _, err := c.Ver(ctx, 1); !errors.Is(err, ErrNaoExiste) {
		t.Errorf("com 404, Ver devolveu %v", err)
	}
	status, resposta = 409, `{"erro":"email ja cadastrado"}`
	_, err = c.Criar(ctx, "a", "b")
	var api *ErroAPI
	if !errors.As(err, &api) || api.Status != 409 || api.Error() != "a API respondeu 409: email ja cadastrado" {
		t.Errorf("com 409, Criar devolveu %v", err)
	}
	status, resposta = 502, "<html>"
	if err = c.Apagar(ctx, 1); !errors.As(err, &api) || api.Mensagem != "Bad Gateway" {
		t.Errorf("com 502 e HTML, Apagar devolveu %v", err)
	}
	status, resposta = 200, "<html>"
	if _, err = c.Ver(ctx, 4); err == nil || !strings.HasPrefix(err.Error(), "GET /contatos/4: ") {
		t.Errorf("com um corpo ilegivel, Ver devolveu %v", err)
	}
	status, resposta = 200, `{"nome":"`+strings.Repeat("a", 2<<20)+`"}`
	if _, err = c.Ver(ctx, 5); err == nil {
		t.Errorf("um corpo de 2 MB foi lido inteiro")
	}
	if e.fechados != e.pedidos {
		t.Errorf("de %d respostas, %d corpos foram fechados", e.pedidos, e.fechados)
	}
}

func TestRedeEPrazo(t *testing.T) {
	espera := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-espera:
		case <-r.Context().Done():
		}
	}))
	c := Novo(srv.URL, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	inicio := time.Now()
	if _, err := c.Ver(ctx, 1); !errors.Is(err, context.DeadlineExceeded) || !strings.HasPrefix(err.Error(), "GET /contatos/1: ") {
		t.Errorf("com o prazo esgotado, Ver devolveu %v", err)
	}
	if time.Since(inicio) > 2*time.Second {
		t.Errorf("o contexto nao cancelou o pedido")
	}
	close(espera)
	srv.Close()
	if err := c.Apagar(context.Background(), 1); err == nil || !strings.HasPrefix(err.Error(), "DELETE /contatos/1: ") {
		t.Errorf("com o servidor desligado, Apagar devolveu %v", err)
	}
}

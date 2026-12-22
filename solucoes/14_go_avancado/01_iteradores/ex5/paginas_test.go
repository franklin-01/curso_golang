package paginas_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"paginas"
)

// api responde com uma pagina para cada valor de depois; "" e um 500.
type api struct {
	paginas map[string]string
	pedidos []string
}

func (a *api) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.pedidos = append(a.pedidos, r.URL.RawQuery)
	p := a.paginas[r.URL.Query().Get("depois")]
	if p == "" {
		w.WriteHeader(http.StatusInternalServerError)
		p = `{"itens":[]}`
	}
	fmt.Fprint(w, p)
}

const primeira = `{"itens":[{"id":1,"nome":"a"},{"id":2,"nome":"b"}],"proximo":2}`

// percorrer junta os IDs, ate maximo, e devolve o erro.
func percorrer(t *testing.T, ctx context.Context, a *api, maximo int) (ids []int64, erro error) {
	t.Helper()
	srv := httptest.NewServer(a)
	defer srv.Close()
	c := paginas.Cliente{HTTP: srv.Client(), Base: srv.URL, Limite: 2}
	for p, err := range c.Produtos(ctx) {
		if err != nil {
			erro = err
			continue
		}
		if ids = append(ids, p.ID); len(ids) == maximo {
			break
		}
	}
	return ids, erro
}

func deve(t *testing.T, a *api, maximo int, certo string, falha bool, pedidos int) {
	t.Helper()
	ids, err := percorrer(t, t.Context(), a, maximo)
	if fmt.Sprint(ids) != certo || (err != nil) != falha || len(a.pedidos) != pedidos {
		t.Errorf("veio %v, %v, com %d pedidos; esperado %s, erro = %v, com %d", ids, err, len(a.pedidos), certo, falha, pedidos)
	}
}

func TestTudo(t *testing.T) {
	a := &api{paginas: map[string]string{"": primeira, "2": `{"itens":[{"id":3}]}`}}
	deve(t, a, 99, "[1 2 3]", false, 2)
	if a.pedidos[0] != "limite=2" {
		t.Errorf("o primeiro pedido foi %s", a.pedidos[0])
	}
}

func TestPaginaVazia(t *testing.T) {
	deve(t, &api{paginas: map[string]string{"": `{"itens":[],"proximo":2}`, "2": `{"itens":[{"id":3}]}`}}, 99, "[3]", false, 2)
}

func TestBreakNaoBuscaMais(t *testing.T) {
	deve(t, &api{paginas: map[string]string{"": primeira}}, 2, "[1 2]", false, 1)
}

func TestStatus(t *testing.T) {
	deve(t, &api{paginas: map[string]string{"": primeira}}, 99, "[1 2]", true, 2)
}

func TestJSONErrado(t *testing.T) {
	deve(t, &api{paginas: map[string]string{"": `{"itens":`}}, 99, "[]", true, 1)
}

func TestCursorRepetido(t *testing.T) {
	a := &api{paginas: map[string]string{"": primeira, "2": `{"itens":[{"id":3}],"proximo":1}`, "1": `{"itens":[]}`}}
	deve(t, a, 99, "[1 2]", true, 2)
}

func TestContexto(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := percorrer(t, ctx, &api{paginas: map[string]string{"": primeira}}, 99)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("o erro foi %v; esperado context.Canceled", err)
	}
}

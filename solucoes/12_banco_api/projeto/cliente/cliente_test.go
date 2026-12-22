package cliente_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"exemplo.com/tarefas/api"
	"exemplo.com/tarefas/banco"
	"exemplo.com/tarefas/cliente"
	"exemplo.com/tarefas/tarefa"
)

// novo liga o cliente a uma API de verdade, com um banco temporario.
func novo(t *testing.T) *cliente.Cliente {
	t.Helper()
	b, err := banco.Abrir(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(api.Nova(b))
	t.Cleanup(func() { srv.Close(); b.Fechar() })
	return cliente.Novo(srv.URL + "/")
}

func TestCaminhoCompleto(t *testing.T) {
	c := novo(t)
	n, err := c.Criar(t.Context(), "pao", "2026-01-02", []string{"casa"})
	if err != nil || n.ID != 1 || n.Prazo != "2026-01-02" {
		t.Fatalf("Criar = %+v, %v", n, err)
	}
	if err := c.Feita(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	nao := false
	if lista, err := c.Listar(t.Context(), tarefa.Filtro{Feita: &nao}); len(lista) != 0 || err != nil {
		t.Errorf("Listar = %+v, %v; esperado nada", lista, err)
	}
	if lista, err := c.Listar(t.Context(), tarefa.Filtro{Etiqueta: "casa"}); len(lista) != 1 || err != nil {
		t.Errorf("Listar = %+v, %v; esperado uma", lista, err)
	}
	if err := c.Apagar(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	if err := c.Apagar(t.Context(), 1); !errors.Is(err, tarefa.ErrNaoExiste) {
		t.Errorf("Apagar = %v; esperado ErrNaoExiste", err)
	}
}

func TestPaginas(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("depois") == "0" {
			fmt.Fprint(w, `{"itens":[{"id":1},{"id":2}],"proximo":2}`)
			return
		}
		fmt.Fprint(w, `{"itens":[{"id":3}]}`)
	}))
	defer srv.Close()
	if lista, err := cliente.Novo(srv.URL).Listar(t.Context(), tarefa.Filtro{}); len(lista) != 3 || err != nil {
		t.Errorf("Listar = %+v, %v; esperado 3", lista, err)
	}
}

func TestErros(t *testing.T) {
	_, err := novo(t).Criar(t.Context(), "", "", nil)
	if err == nil || !strings.Contains(err.Error(), "titulo") {
		t.Errorf("Criar = %v; esperado o campo titulo", err)
	}
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	if err := cliente.Novo(srv.URL).Feita(t.Context(), 1); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("sem JSON, Feita = %v; esperado o status", err)
	}
}

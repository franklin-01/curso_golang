package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"exemplo.com/tarefas/api"
	"exemplo.com/tarefas/tarefa"
)

// memoria e um dube com uma tarefa so, a 1. Com err, tudo falha.
type memoria struct {
	tarefa tarefa.Tarefa
	filtro tarefa.Filtro // o ultimo recebido
	lista  []tarefa.Tarefa
	err    error
}

func (m *memoria) Criar(_ context.Context, t tarefa.Tarefa) (tarefa.Tarefa, error) {
	t.ID = 7
	return t, m.err
}

func (m *memoria) Ver(_ context.Context, id int64) (tarefa.Tarefa, error) {
	if id != 1 {
		return tarefa.Tarefa{}, tarefa.ErrNaoExiste
	}
	return m.tarefa, m.err
}

func (m *memoria) Listar(_ context.Context, f tarefa.Filtro) ([]tarefa.Tarefa, error) {
	m.filtro = f
	return m.lista, m.err
}

func (m *memoria) Mudar(_ context.Context, t tarefa.Tarefa) error {
	m.tarefa = t
	return m.err
}

func (m *memoria) Apagar(ctx context.Context, id int64) error {
	_, err := m.Ver(ctx, id)
	return err
}

func deve(t *testing.T, h http.Handler, pedido, corpo string, status int, textos ...string) {
	t.Helper()
	metodo, url, _ := strings.Cut(pedido, " ")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(metodo, url, strings.NewReader(corpo)))
	if w.Code != status {
		t.Errorf("%s: status %d; esperado %d (%s)", pedido, w.Code, status, w.Body)
	}
	for _, texto := range textos {
		if !strings.Contains(w.Body.String(), texto) {
			t.Errorf("%s: falta %s em %s", pedido, texto, w.Body)
		}
	}
}

func TestCriar(t *testing.T) {
	h := api.Nova(&memoria{})
	deve(t, h, "POST /tarefas", `{"titulo":"x"}`, 201, `"id":7`, `"etiquetas":[]`)
	deve(t, h, "POST /tarefas", `{"titulo":""}`, 422, `"campos":{"titulo":`)
	deve(t, h, "POST /tarefas", `{"id":1}`, 400)
	deve(t, h, "POST /tarefas", `{}{}`, 400)
}

func TestMudar(t *testing.T) {
	m := &memoria{tarefa: tarefa.Tarefa{ID: 1, Titulo: "x", Prazo: "2026-01-02"}}
	h := api.Nova(m)
	deve(t, h, "PATCH /tarefas/1", `{"feita":true}`, 200, `"titulo":"x","feita":true,"prazo":"2026-01-02"`)
	deve(t, h, "PATCH /tarefas/1", `{"prazo":"x"}`, 422)
	deve(t, h, "PATCH /tarefas/2", `{}`, 404)
	if !m.tarefa.Feita || m.tarefa.Prazo != "2026-01-02" {
		t.Errorf("ficou gravado %+v", m.tarefa)
	}
}

func TestVerEApagar(t *testing.T) {
	h := api.Nova(&memoria{tarefa: tarefa.Tarefa{ID: 1, Titulo: "x"}})
	deve(t, h, "GET /tarefas/1", "", 200, `"titulo":"x"`)
	deve(t, h, "GET /tarefas/x", "", 404)
	deve(t, h, "DELETE /tarefas/1", "", 204)
	deve(t, h, "DELETE /tarefas/2", "", 404)
}

func TestListar(t *testing.T) {
	m := &memoria{lista: []tarefa.Tarefa{{ID: 3}, {ID: 5}}}
	h := api.Nova(m)
	deve(t, h, "GET /tarefas?limite=1&feita=true&etiqueta=a&busca=b&depois=2", "", 200, `"proximo":3`)
	if f := m.filtro; f.Limite != 2 || !*f.Feita || f.Etiqueta != "a" || f.Busca != "b" || f.Depois != 2 {
		t.Errorf("o filtro foi %+v", f)
	}
	for _, q := range []string{"limite=0", "feita=x", "depois=x"} {
		deve(t, h, "GET /tarefas?"+q, "", 400)
	}
}

func TestErroInterno(t *testing.T) {
	h := api.Nova(&memoria{err: errors.New("segredo")})
	deve(t, h, "GET /tarefas", "", 500, `{"erro":"erro interno"}`)
	deve(t, h, "POST /tarefas", `{"titulo":"x"}`, 500, "erro interno")
}

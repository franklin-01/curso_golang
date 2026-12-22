package api_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"exemplo.com/tarefas/api"
	"exemplo.com/tarefas/banco"
	"exemplo.com/tarefas/tarefa"
)

func TestCorretorAPI(t *testing.T) {
	b, err := banco.Abrir(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	h := api.Nova(b)
	um := `{"id":1,"titulo":"pao","feita":false,"prazo":"2026-03-10","etiquetas":["casa"]}`
	w := pedir(h, "POST", "/tarefas", `{"titulo":" pao ","prazo":"2026-03-10","etiquetas":["Casa"]}`)
	confere(t, "POST", w, 201, um)
	if l := w.Header().Get("Location"); l != "/tarefas/1" {
		t.Errorf("o Location e %q", l)
	}
	dois := `{"id":2,"titulo":"leite","feita":false,"prazo":"","etiquetas":[]}`
	confere(t, "POST minimo", pedir(h, "POST", "/tarefas", `{"titulo":"leite"}`), 201, dois)
	confere(t, "GET", pedir(h, "GET", "/tarefas", ""), 200, `{"itens":[`+um+`,`+dois+`]}`)
	confere(t, "GET com limite", pedir(h, "GET", "/tarefas?limite=1", ""), 200, `{"itens":[`+um+`],"proximo":1}`)
	confere(t, "GET com depois", pedir(h, "GET", "/tarefas?limite=1&depois=1", ""), 200, `{"itens":[`+dois+`]}`)
	confere(t, "GET com etiqueta e busca", pedir(h, "GET", "/tarefas?etiqueta=casa&busca=PA&feita=false", ""), 200, `{"itens":[`+um+`]}`)
	confere(t, "GET feitas", pedir(h, "GET", "/tarefas?feita=true", ""), 200, `{"itens":[]}`)
	for _, q := range []string{"feita=talvez", "limite=0", "limite=101", "depois=x"} {
		confere(t, "GET /tarefas?"+q, pedir(h, "GET", "/tarefas?"+q, ""), 400, "erro")
	}
	confere(t, "PATCH feita", pedir(h, "PATCH", "/tarefas/1", `{"feita":true}`), 200, strings.Replace(um, "false", "true", 1))
	confere(t, "PATCH que limpa", pedir(h, "PATCH", "/tarefas/1", `{"prazo":"","etiquetas":[]}`), 200, `{"id":1,"titulo":"pao","feita":true,"prazo":"","etiquetas":[]}`)
	w = pedir(h, "PATCH", "/tarefas/1", `{"titulo":"","prazo":"x"}`)
	confere(t, "PATCH invalido", w, 422, "")
	if s := w.Body.String(); !strings.Contains(s, `"campos"`) || !strings.Contains(s, `"titulo"`) || !strings.Contains(s, `"prazo"`) {
		t.Errorf("o 422 precisa dizer os campos: %s", s)
	}
	confere(t, "GET /tarefas/1", pedir(h, "GET", "/tarefas/1", ""), 200, `{"id":1,"titulo":"pao","feita":true,"prazo":"","etiquetas":[]}`)
	for _, corpo := range []string{`{`, `{"id":9,"titulo":"x"}`, `{"titulo":"x"} 1`, `{"titulo":5}`} {
		confere(t, "POST com "+corpo, pedir(h, "POST", "/tarefas", corpo), 400, "erro")
	}
	confere(t, "DELETE", pedir(h, "DELETE", "/tarefas/1", ""), 204, "")
	for _, m := range []string{"GET", "DELETE", "PATCH"} {
		confere(t, m+" de uma apagada", pedir(h, m, "/tarefas/1", `{}`), 404, "erro")
	}
}

type quebrado struct{ tarefa.Armazem }

func (quebrado) Listar(context.Context, tarefa.Filtro) ([]tarefa.Tarefa, error) {
	return nil, errors.New("segredo")
}

func TestCorretorErroInterno(t *testing.T) {
	confere(t, "com o banco quebrado", pedir(api.Nova(quebrado{}), "GET", "/tarefas", ""), 500, `{"erro":"erro interno"}`)
}

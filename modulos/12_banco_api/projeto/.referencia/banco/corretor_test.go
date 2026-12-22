package banco_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"exemplo.com/tarefas/banco"
	"exemplo.com/tarefas/tarefa"
)

var _ tarefa.Armazem = (*banco.Banco)(nil)

func TestCorretorBanco(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "t.db")
	b, err := banco.Abrir(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i := range 5 {
		n := tarefa.Tarefa{Titulo: fmt.Sprintf("Titulo %d", i+1), Feita: i%2 == 1, Etiquetas: []string{"a", fmt.Sprintf("e%d", i%2)}}
		if n, err := b.Criar(ctx, n); n.ID != int64(i+1) || err != nil {
			t.Fatalf("Criar devolveu %+v e %v", n, err)
		}
	}
	sim := true
	ver := func(f tarefa.Filtro, certo string) {
		t.Helper()
		lista, err := b.Listar(ctx, f)
		var ids []int64
		for _, n := range lista {
			ids = append(ids, n.ID)
			if len(n.Etiquetas) != 2 {
				t.Errorf("a tarefa %d veio com as etiquetas %v; o certo e duas", n.ID, n.Etiquetas)
			}
		}
		if fmt.Sprint(ids) != certo || err != nil {
			t.Errorf("Listar(%+v) devolveu %v e %v; o certo e %s", f, ids, err, certo)
		}
	}
	ver(tarefa.Filtro{Limite: 10}, "[1 2 3 4 5]")
	ver(tarefa.Filtro{Limite: 2, Depois: 2}, "[3 4]")
	ver(tarefa.Filtro{Limite: 10, Feita: &sim}, "[2 4]")
	ver(tarefa.Filtro{Limite: 10, Etiqueta: "e0"}, "[1 3 5]")
	ver(tarefa.Filtro{Limite: 10, Busca: "TITULO 3"}, "[3]")
	ver(tarefa.Filtro{Limite: 10, Busca: "%"}, "[]")
	if err := b.Mudar(ctx, tarefa.Tarefa{ID: 1, Titulo: "novo", Prazo: "2026-01-01", Etiquetas: []string{"z"}}); err != nil {
		t.Errorf("Mudar devolveu %v", err)
	}
	b.Fechar()
	if b, err = banco.Abrir(arquivo); err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	if n, err := b.Ver(ctx, 1); fmt.Sprintf("%+v", n) != "{ID:1 Titulo:novo Feita:false Prazo:2026-01-01 Etiquetas:[z]}" || err != nil {
		t.Errorf("Ver devolveu %+v e %v", n, err)
	}
	if err := b.Apagar(ctx, 5); err != nil {
		t.Errorf("Apagar devolveu %v", err)
	}
	_, err1 := b.Ver(ctx, 5)
	for nome, err := range map[string]error{"Ver": err1, "Apagar": b.Apagar(ctx, 5), "Mudar": b.Mudar(ctx, tarefa.Tarefa{ID: 5, Titulo: "x"})} {
		if !errors.Is(err, tarefa.ErrNaoExiste) {
			t.Errorf("%s de uma apagada devolveu %v", nome, err)
		}
	}
	if n, _ := b.Criar(ctx, tarefa.Tarefa{Titulo: "x"}); n.ID != 6 {
		t.Errorf("depois de apagar a 5, a nova ficou com o id %d; o certo e 6", n.ID)
	}
}

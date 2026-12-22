package banco_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"exemplo.com/tarefas/banco"
	"exemplo.com/tarefas/tarefa"
)

func novo(t *testing.T) *banco.Banco {
	t.Helper()
	b, err := banco.Abrir(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	for _, n := range []tarefa.Tarefa{
		{Titulo: "Pao", Etiquetas: []string{"casa", "rapida"}},
		{Titulo: "Relatorio", Feita: true, Prazo: "2026-01-02", Etiquetas: []string{"trabalho"}},
		{Titulo: "Leite"},
	} {
		if _, err := b.Criar(t.Context(), n); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func TestVer(t *testing.T) {
	certo := tarefa.Tarefa{ID: 1, Titulo: "Pao", Etiquetas: []string{"casa", "rapida"}}
	if n, err := novo(t).Ver(t.Context(), 1); err != nil || !reflect.DeepEqual(n, certo) {
		t.Errorf("Ver = %+v, %v; esperado %+v", n, err, certo)
	}
}

func TestListar(t *testing.T) {
	b := novo(t)
	sim := true
	casos := []struct {
		nome   string
		filtro tarefa.Filtro
		ids    []int64
	}{
		{"todas", tarefa.Filtro{Limite: 9}, []int64{1, 2, 3}},
		{"limite", tarefa.Filtro{Limite: 1}, []int64{1}},
		{"depois", tarefa.Filtro{Limite: 9, Depois: 1}, []int64{2, 3}},
		{"feitas", tarefa.Filtro{Limite: 9, Feita: &sim}, []int64{2}},
		{"etiqueta", tarefa.Filtro{Limite: 9, Etiqueta: "Casa"}, []int64{1}},
		{"busca", tarefa.Filtro{Limite: 9, Busca: "LE"}, []int64{3}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			lista, err := b.Listar(t.Context(), c.filtro)
			var ids []int64
			for _, n := range lista {
				ids = append(ids, n.ID)
			}
			if err != nil || !reflect.DeepEqual(ids, c.ids) {
				t.Errorf("vieram %v, %v; esperado %v", ids, err, c.ids)
			}
		})
	}
}

func TestMudar(t *testing.T) {
	b := novo(t)
	certo := tarefa.Tarefa{ID: 1, Titulo: "Bolo", Feita: true, Etiquetas: []string{"x"}}
	if err := b.Mudar(t.Context(), certo); err != nil {
		t.Fatal(err)
	}
	if n, err := b.Ver(t.Context(), 1); err != nil || !reflect.DeepEqual(n, certo) {
		t.Errorf("Ver = %+v, %v; esperado %+v", n, err, certo)
	}
}

func TestNaoExiste(t *testing.T) {
	b := novo(t)
	if err := b.Apagar(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	_, err := b.Ver(t.Context(), 1)
	for _, err := range []error{err, b.Apagar(t.Context(), 1), b.Mudar(t.Context(), tarefa.Tarefa{ID: 1})} {
		if !errors.Is(err, tarefa.ErrNaoExiste) {
			t.Errorf("o erro foi %v; esperado ErrNaoExiste", err)
		}
	}
}

func TestContextoCancelado(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := novo(t).Criar(ctx, tarefa.Tarefa{Titulo: "x"}); !errors.Is(err, context.Canceled) {
		t.Errorf("Criar = %v; esperado context.Canceled", err)
	}
}

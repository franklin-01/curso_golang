package lista_test

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"exemplo.com/tarefas/lista"
)

func nova(t *testing.T) *lista.Lista {
	t.Helper()
	l, err := lista.Carregar(filepath.Join(t.TempDir(), "nada.json"))
	if err != nil {
		t.Fatalf("Carregar: %v", err)
	}
	return l
}

func adicionar(t *testing.T, l *lista.Lista, prioridades ...string) {
	t.Helper()
	for _, p := range prioridades {
		if _, err := l.Adicionar("tarefa", p, ""); err != nil {
			t.Fatalf("Adicionar com prioridade %q: %v", p, err)
		}
	}
}

func confereIDs(t *testing.T, tarefas []lista.Tarefa, esperado ...int) {
	t.Helper()
	var ids []int
	for _, tarefa := range tarefas {
		ids = append(ids, tarefa.ID)
	}
	if !slices.Equal(ids, esperado) {
		t.Errorf("os IDs sao %v; esperado %v", ids, esperado)
	}
}

func TestAdicionar(t *testing.T) {
	l := nova(t)
	id, err := l.Adicionar("Pagar a luz", "alta", "2026-03-10")
	if id != 1 || err != nil {
		t.Fatalf("Adicionar = %d, %v; esperado 1, nil", id, err)
	}
	esperado := lista.Tarefa{ID: 1, Texto: "Pagar a luz", Prioridade: "alta", Vence: "2026-03-10"}
	if r := l.Tarefas(true); len(r) != 1 || r[0] != esperado {
		t.Errorf("Tarefas = %+v; esperado %+v", r, esperado)
	}
}

func TestAdicionarErros(t *testing.T) {
	casos := []struct {
		nome, texto, prioridade, vence string
		esperado                       error
	}{
		{"texto vazio", "", "alta", "", lista.ErrTexto},
		{"so espacos", "  \t", "alta", "", lista.ErrTexto},
		{"prioridade desconhecida", "x", "urgente", "", lista.ErrPrioridade},
		{"prioridade vazia", "x", "", "", lista.ErrPrioridade},
		{"data impossivel", "x", "alta", "2026-02-30", lista.ErrData},
		{"data em outro formato", "x", "alta", "10/03/2026", lista.ErrData},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			l := nova(t)
			if _, err := l.Adicionar(c.texto, c.prioridade, c.vence); !errors.Is(err, c.esperado) {
				t.Errorf("o erro foi %v; esperado %v", err, c.esperado)
			}
			if n := len(l.Tarefas(true)); n != 0 {
				t.Errorf("um erro deixou %d tarefa(s) na lista", n)
			}
		})
	}
}

func TestOrdem(t *testing.T) {
	l := nova(t)
	adicionar(t, l, "baixa", "media", "alta", "alta", "media")
	l.Concluir(3)
	t.Run("todas", func(t *testing.T) { confereIDs(t, l.Tarefas(true), 4, 2, 5, 1, 3) })
	t.Run("pendentes", func(t *testing.T) { confereIDs(t, l.Tarefas(false), 4, 2, 5, 1) })
}

func TestTarefasDevolveCopia(t *testing.T) {
	l := nova(t)
	adicionar(t, l, "alta")
	l.Tarefas(true)[0].Texto = "mudei"
	if r := l.Tarefas(true)[0].Texto; r != "tarefa" {
		t.Errorf("a lista mudou para %q", r)
	}
}

func TestTarefasNuncaENil(t *testing.T) {
	if l := nova(t); l.Tarefas(true) == nil || l.Tarefas(false) == nil {
		t.Error("Tarefas devolveu nil; esperado um slice vazio")
	}
}

func TestConcluir(t *testing.T) {
	l := nova(t)
	adicionar(t, l, "alta", "alta")
	if err := l.Concluir(2); err != nil {
		t.Fatalf("Concluir(2): %v", err)
	}
	confereIDs(t, l.Tarefas(false), 1)
	if err := l.Concluir(2); !errors.Is(err, lista.ErrJaConcluida) {
		t.Errorf("Concluir de novo devolveu %v; esperado ErrJaConcluida", err)
	}
	if err := l.Concluir(9); !errors.Is(err, lista.ErrNaoEncontrada) {
		t.Errorf("Concluir(9) devolveu %v; esperado ErrNaoEncontrada", err)
	}
}

func TestRemover(t *testing.T) {
	l := nova(t)
	adicionar(t, l, "alta", "alta", "alta")
	if err := l.Remover(2); err != nil {
		t.Fatalf("Remover(2): %v", err)
	}
	confereIDs(t, l.Tarefas(true), 1, 3)
	if err := l.Remover(2); !errors.Is(err, lista.ErrNaoEncontrada) {
		t.Errorf("Remover de novo devolveu %v; esperado ErrNaoEncontrada", err)
	}
}

func TestAtrasada(t *testing.T) {
	casos := []struct {
		nome     string
		tarefa   lista.Tarefa
		hoje     string
		esperado bool
	}{
		{"antes", lista.Tarefa{Vence: "2026-03-10"}, "2026-03-09 12:00", false},
		{"no dia, a meia-noite", lista.Tarefa{Vence: "2026-03-10"}, "2026-03-10 00:00", false},
		{"no dia, a tarde", lista.Tarefa{Vence: "2026-03-10"}, "2026-03-10 15:00", false},
		{"no dia seguinte", lista.Tarefa{Vence: "2026-03-10"}, "2026-03-11 00:00", true},
		{"sem data", lista.Tarefa{}, "2026-03-11 00:00", false},
		{"concluida", lista.Tarefa{Vence: "2026-03-10", Feita: true}, "2026-03-20 00:00", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			hoje, err := time.Parse("2006-01-02 15:04", c.hoje)
			if err != nil {
				t.Fatal(err)
			}
			if r := c.tarefa.Atrasada(hoje); r != c.esperado {
				t.Errorf("Atrasada(%s) = %v; esperado %v", c.hoje, r, c.esperado)
			}
		})
	}
}

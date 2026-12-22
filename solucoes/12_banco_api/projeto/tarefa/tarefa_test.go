package tarefa_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"exemplo.com/tarefas/tarefa"
)

func TestValidar(t *testing.T) {
	casos := []struct {
		nome   string
		tarefa tarefa.Tarefa
		campos string // com erro, em ordem
	}{
		{"certa", tarefa.Tarefa{Titulo: "x", Prazo: "2026-01-02"}, ""},
		{"sem titulo", tarefa.Tarefa{Titulo: "  "}, "titulo"},
		{"titulo longo", tarefa.Tarefa{Titulo: strings.Repeat("x", 101)}, "titulo"},
		{"prazo", tarefa.Tarefa{Titulo: "x", Prazo: "amanha"}, "prazo"},
		{"etiqueta vazia", tarefa.Tarefa{Titulo: "x", Etiquetas: []string{""}}, "etiquetas"},
		{"tudo", tarefa.Tarefa{Prazo: "x", Etiquetas: []string{""}}, "etiquetas prazo titulo"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := c.tarefa.Validar()
			if c.campos == "" {
				if err != nil {
					t.Errorf("Validar = %v", err)
				}
				return
			}
			var e *tarefa.ErroValidacao
			if !errors.As(err, &e) {
				t.Fatalf("Validar = %v; esperado um ErroValidacao", err)
			}
			for _, campo := range strings.Fields(c.campos) {
				if e.Campos[campo] == "" || !strings.Contains(e.Error(), campo) {
					t.Errorf("falta o campo %s em %v", campo, e)
				}
			}
		})
	}
}

func TestArrumar(t *testing.T) {
	n, err := tarefa.Tarefa{Titulo: " x ", Etiquetas: []string{"B", "a", "b"}}.Validar()
	if err != nil || n.Titulo != "x" || !slices.Equal(n.Etiquetas, []string{"a", "b"}) {
		t.Errorf("Validar = %+v, %v", n, err)
	}
}

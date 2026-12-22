package tarefa_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"exemplo.com/tarefas/tarefa"
)

func TestCorretorValidar(t *testing.T) {
	n, err := tarefa.Tarefa{Titulo: "  comprar pao ", Prazo: "2026-03-10", Etiquetas: []string{"Urgente", " casa", "urgente"}}.Validar()
	if err != nil || n.Titulo != "comprar pao" || !slices.Equal(n.Etiquetas, []string{"casa", "urgente"}) {
		t.Errorf("Validar devolveu %+v e %v", n, err)
	}
	if _, err := (tarefa.Tarefa{Titulo: strings.Repeat("é", 100)}).Validar(); err != nil {
		t.Errorf("um titulo de 100 caracteres foi recusado: %v", err)
	}
	_, err = tarefa.Tarefa{Titulo: " ", Prazo: "2026-02-30", Etiquetas: []string{"a", " "}}.Validar()
	var e *tarefa.ErroValidacao
	if !errors.As(err, &e) || e.Campos["titulo"] == "" || e.Campos["prazo"] == "" || e.Campos["etiquetas"] == "" || len(e.Campos) != 3 {
		t.Errorf("com tres campos errados, o erro foi %#v", err)
	}
	if _, err = (tarefa.Tarefa{Titulo: strings.Repeat("a", 101)}).Validar(); !errors.As(err, &e) || len(e.Campos) != 1 {
		t.Errorf("com um titulo de 101 caracteres, o erro foi %v", err)
	}
}

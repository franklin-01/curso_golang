package lista_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"exemplo.com/tarefas/lista"
)

func ids(l *lista.Lista, todas bool) string {
	var r []int
	for _, t := range l.Tarefas(todas) {
		r = append(r, t.ID)
	}
	return fmt.Sprint(r)
}

func TestCorretor(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "d.json")
	l, err := lista.Carregar(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	for _, texto := range []string{"", " \t"} {
		if _, err := l.Adicionar(texto, "alta", ""); !errors.Is(err, lista.ErrTexto) {
			t.Errorf("Adicionar(%q) devolveu %v; o certo e ErrTexto", texto, err)
		}
	}
	for _, p := range []string{"baixa", "media", "alta", "media", "alta"} {
		if _, err := l.Adicionar("x", p, ""); err != nil {
			t.Fatal(err)
		}
	}
	l.Concluir(3)
	if r := ids(l, true); r != "[5 2 4 1 3]" {
		t.Errorf("a ordem das tarefas e %s; o certo e [5 2 4 1 3]", r)
	}
	copia := l.Tarefas(true)
	copia[0].Texto = "mudei"
	if l.Tarefas(true)[0].Texto == "mudei" {
		t.Errorf("mudar o resultado de Tarefas(true) mudou a lista")
	}
	l.Remover(5)
	if err := l.Salvar(arquivo); err != nil {
		t.Fatal(err)
	}
	if l, err = lista.Carregar(arquivo); err != nil {
		t.Fatal(err)
	}
	if id, _ := l.Adicionar("y", "alta", ""); id != 6 {
		t.Errorf("depois de remover a tarefa 5, salvar e carregar, o novo ID foi %d; o certo e 6", id)
	}
	dia := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	tarefa := lista.Tarefa{Vence: "2026-03-10"}
	if tarefa.Atrasada(dia.Add(15 * time.Hour)) {
		t.Errorf("as 15h do dia do vencimento, a tarefa ainda nao esta atrasada")
	}
	if !tarefa.Atrasada(dia.AddDate(0, 0, 1)) {
		t.Errorf("no dia seguinte ao vencimento, a tarefa esta atrasada")
	}
	vazia, _ := lista.Carregar(filepath.Join(t.TempDir(), "nada"))
	if vazia.Tarefas(true) == nil {
		t.Errorf("Tarefas(true) de uma lista vazia devolveu nil")
	}
}

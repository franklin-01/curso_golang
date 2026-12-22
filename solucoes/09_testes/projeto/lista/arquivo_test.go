package lista_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"exemplo.com/tarefas/lista"
)

// recarregar salva a lista e a le de novo.
func recarregar(t *testing.T, l *lista.Lista) *lista.Lista {
	t.Helper()
	arquivo := filepath.Join(t.TempDir(), "tarefas.json")
	if err := l.Salvar(arquivo); err != nil {
		t.Fatalf("Salvar: %v", err)
	}
	nova, err := lista.Carregar(arquivo)
	if err != nil {
		t.Fatalf("Carregar: %v", err)
	}
	return nova
}

func TestSalvarECarregar(t *testing.T) {
	l := nova(t)
	l.Adicionar("a", "alta", "2026-03-10")
	l.Adicionar("b", "baixa", "")
	l.Concluir(2)
	if r := recarregar(t, l).Tarefas(true); !slices.Equal(r, l.Tarefas(true)) {
		t.Errorf("voltou %+v; esperado %+v", r, l.Tarefas(true))
	}
}

func TestIDNaoEReaproveitado(t *testing.T) {
	l := nova(t)
	adicionar(t, l, "alta", "alta")
	l.Remover(2)
	l = recarregar(t, l)
	if id, _ := l.Adicionar("nova", "alta", ""); id != 3 {
		t.Errorf("o novo ID e %d; esperado 3", id)
	}
}

func TestSalvarNaoDeixaSobras(t *testing.T) {
	pasta := t.TempDir()
	if err := nova(t).Salvar(filepath.Join(pasta, "x.json")); err != nil {
		t.Fatal(err)
	}
	if itens, _ := os.ReadDir(pasta); len(itens) != 1 {
		t.Errorf("a pasta ficou com %v; esperado so x.json", itens)
	}
}

func TestSalvarSemPasta(t *testing.T) {
	if err := nova(t).Salvar(filepath.Join(t.TempDir(), "nao", "x.json")); err == nil {
		t.Error("Salvar em uma pasta que nao existe deveria devolver um erro")
	}
}

func TestCarregarCorrompido(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "x.json")
	os.WriteFile(arquivo, []byte("{"), 0o600)
	if _, err := lista.Carregar(arquivo); err == nil {
		t.Error("um arquivo corrompido foi aceito")
	}
}

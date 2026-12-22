package deposito_test

import (
	"os"
	"path/filepath"
	"testing"

	"estoque/deposito"
)

func TestCarregarSalvar(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "e.json")
	d, err := deposito.Carregar(arquivo)
	if err != nil || d == nil {
		t.Fatalf("sem arquivo, Carregar devolveu %v e %v; o certo e um deposito vazio", d, err)
	}
	if err := d.Salvar(arquivo); err != nil {
		t.Errorf("Salvar devolveu %v", err)
	}
	if _, err := deposito.Carregar(arquivo); err != nil {
		t.Errorf("Carregar nao leu o que Salvar gravou: %v", err)
	}
	os.WriteFile(arquivo, []byte("{x"), 0o644)
	if _, err := deposito.Carregar(arquivo); err == nil {
		t.Errorf("Carregar aceitou um arquivo corrompido")
	}
}

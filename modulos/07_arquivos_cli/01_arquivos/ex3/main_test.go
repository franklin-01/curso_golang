package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNumerar(t *testing.T) {
	pasta := t.TempDir()
	origem, destino := filepath.Join(pasta, "a"), filepath.Join(pasta, "b")
	os.WriteFile(origem, []byte("x\n\ny\n"), 0o644)
	os.WriteFile(destino, []byte("conteudo antigo, bem mais comprido que o novo\n"), 0o644)
	n, err := numerar(origem, destino)
	if n != 3 || err != nil {
		t.Errorf("numerar devolveu %d e %v; o certo e 3 e nil", n, err)
	}
	dados, _ := os.ReadFile(destino)
	if string(dados) != "  1  x\n  2  \n  3  y\n" {
		t.Errorf("o destino ficou assim: %q", dados)
	}
	novo := filepath.Join(pasta, "c")
	_, err = numerar(filepath.Join(pasta, "nada"), novo)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("sem a origem, o erro foi %v; ele deve embrulhar o original", err)
	}
	if _, err := os.Stat(novo); err == nil {
		t.Errorf("o destino foi criado mesmo sem a origem")
	}
}

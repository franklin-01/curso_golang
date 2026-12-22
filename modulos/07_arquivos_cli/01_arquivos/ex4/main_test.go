package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfig(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "c")
	m, err := carregar(arquivo)
	if err != nil || m == nil || len(m) != 0 {
		t.Fatalf("sem arquivo, carregar devolveu %v e %v; o certo e um map vazio e nil", m, err)
	}
	os.WriteFile(arquivo, []byte("# oi\n\n b = 2 \na=x=y\n"), 0o644)
	m, err = carregar(arquivo)
	if err != nil || len(m) != 2 || m["b"] != "2" || m["a"] != "x=y" {
		t.Errorf("carregar devolveu %v e %v", m, err)
	}
	if err := salvar(arquivo, m); err != nil {
		t.Errorf("salvar devolveu %v", err)
	}
	if dados, _ := os.ReadFile(arquivo); string(dados) != "a=x=y\nb=2\n" {
		t.Errorf("salvar gravou %q", dados)
	}
	os.WriteFile(arquivo, []byte("a=1\nerrado\n"), 0o644)
	if _, err := carregar(arquivo); err == nil || err.Error() != "linha 2: falta o sinal =" {
		t.Errorf("com a linha 2 errada, o erro foi %v", err)
	}
}

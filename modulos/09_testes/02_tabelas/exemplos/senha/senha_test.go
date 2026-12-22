package senha_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"senha"
)

func TestProblemas(t *testing.T) {
	casos := []struct {
		nome     string
		senha    string
		esperado []string
	}{
		{"boa", "abcdefg1", nil},
		{"curta", "abcdef1", []string{"curta"}},
		{"sem numero", "abcdefgh", []string{"sem numero"}},
		{"os dois", "", []string{"curta", "sem numero"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if r := senha.Problemas(c.senha); !slices.Equal(r, c.esperado) {
				t.Errorf("Problemas(%q) = %q; esperado %q", c.senha, r, c.esperado)
			}
		})
	}
}

func criarLista(t *testing.T, conteudo string) string {
	t.Helper()
	arquivo := filepath.Join(t.TempDir(), "proibidas.txt")
	if err := os.WriteFile(arquivo, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	return arquivo
}

func TestProibida(t *testing.T) {
	arquivo := criarLista(t, "123456\nsenha\n")
	for s, esperado := range map[string]bool{"senha": true, "sen": false, "": false} {
		if r, err := senha.Proibida(s, arquivo); r != esperado || err != nil {
			t.Errorf("Proibida(%q) = %v, %v; esperado %v", s, r, err, esperado)
		}
	}
	if _, err := senha.Proibida("x", arquivo+"nao"); err == nil {
		t.Error("sem o arquivo, esperava um erro")
	}
}

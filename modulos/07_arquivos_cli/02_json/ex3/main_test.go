package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMetas(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "m.json")
	if l, err := carregar(arquivo); err != nil || len(l) != 0 {
		t.Errorf("sem arquivo, carregar devolveu %v e %v", l, err)
	}
	if err := salvar(arquivo, nil); err != nil {
		t.Errorf("salvar devolveu %v", err)
	}
	if dados, _ := os.ReadFile(arquivo); strings.TrimSpace(string(dados)) != "[]" {
		t.Errorf("uma lista nil foi gravada como %q; o certo e []", dados)
	}
	salvar(arquivo, []Meta{{Texto: "a", Feita: true}, {Texto: "b"}})
	dados, _ := os.ReadFile(arquivo)
	if !strings.Contains(string(dados), "\n    \"texto\": \"a\"") {
		t.Errorf("o arquivo nao tem recuo de 2 espacos:\n%s", dados)
	}
	l, err := carregar(arquivo)
	if err != nil || len(l) != 2 || l[0] != (Meta{Texto: "a", Feita: true}) {
		t.Errorf("carregar devolveu %+v e %v", l, err)
	}
	os.WriteFile(arquivo, []byte("[{]"), 0o644)
	_, err = carregar(arquivo)
	var erroJSON *json.SyntaxError
	if err == nil || !strings.HasPrefix(err.Error(), "ler "+arquivo+": ") || !errors.As(err, &erroJSON) {
		t.Errorf("com o JSON errado, o erro foi %v", err)
	}
}

package main

import (
	"errors"
	"testing"
)

func TestApagar(t *testing.T) {
	if err := apagar("admin", "x"); err != nil {
		t.Errorf("admin deveria poder apagar; o erro foi %v", err)
	}
	err := apagar("leo", "x")
	if err == nil || err.Error() != `apagar "x": sem permissao` {
		t.Errorf("a mensagem foi %v; o certo e apagar \"x\": sem permissao", err)
	}
	if !errors.Is(err, ErrPermissao) {
		t.Errorf("errors.Is nao achou ErrPermissao dentro do erro (faltou %%w?)")
	}
}

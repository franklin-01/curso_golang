package main

import (
	"errors"
	"testing"
)

func TestAlmoxarifado(t *testing.T) {
	a := Novo()
	a.Guardar("porca", 5)
	if err := a.Retirar("porca", 5); err != nil {
		t.Errorf("retirar tudo devolveu %v", err)
	}
	err := a.Retirar("porca", 2)
	var falta *ErroFalta
	if !errors.As(err, &falta) || falta.Item != "porca" || falta.Tem != 0 || falta.Pediu != 2 {
		t.Errorf("esperava ErroFalta{porca 0 2}; o erro foi %v", err)
	}
	if err == nil || err.Error() != "retirar: faltam 2 de porca" {
		t.Errorf("a mensagem foi %v", err)
	}
	if err := a.Retirar("mola", 1); !errors.Is(err, ErrItemDesconhecido) {
		t.Errorf("esperava ErrItemDesconhecido; o erro foi %v", err)
	}
}

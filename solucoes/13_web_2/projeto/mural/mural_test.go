package mural_test

import (
	"errors"
	"strings"
	"testing"

	"exemplo.com/mural/contas"
	"exemplo.com/mural/mural"
)

func TestValidar(t *testing.T) {
	if s, err := mural.Validar(" oi "); s != "oi" || err != nil {
		t.Errorf("Validar = %q, %v; esperado oi", s, err)
	}
	if _, err := mural.Validar(strings.Repeat("ã", 300)); err != nil {
		t.Errorf("300 caracteres: %v", err)
	}
	for _, texto := range []string{"", "  ", strings.Repeat("a", 301)} {
		if _, err := mural.Validar(texto); !errors.Is(err, mural.ErrTexto) {
			t.Errorf("Validar com %d bytes = %v; esperado ErrTexto", len(texto), err)
		}
	}
}

func TestPodeApagar(t *testing.T) {
	r := mural.Recado{AutorID: 1}
	for _, c := range []struct {
		conta contas.Conta
		certo bool
	}{{contas.Conta{ID: 1}, true}, {contas.Conta{ID: 2}, false}, {contas.Conta{ID: 2, Admin: true}, true}, {contas.Conta{}, false}} {
		if mural.PodeApagar(c.conta, r) != c.certo {
			t.Errorf("PodeApagar(%+v) = %v", c.conta, !c.certo)
		}
	}
	if mural.PodeApagar(contas.Conta{}, mural.Recado{}) {
		t.Error("quem nao entrou pode apagar um recado sem autor")
	}
}

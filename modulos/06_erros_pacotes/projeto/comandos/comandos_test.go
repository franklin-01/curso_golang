package comandos_test

import (
	"errors"
	"testing"

	"exemplo.com/agenda/comandos"
	"exemplo.com/agenda/contatos"
)

func TestExecutar(t *testing.T) {
	a := contatos.Nova()
	r, err := comandos.Executar(a, "adicionar; Ana ;1;a@b")
	if err != nil || r != "Contato salvo" {
		t.Errorf("adicionar devolveu %q e %v", r, err)
	}
	if _, err := comandos.Executar(a, "adicionar;Ana;1;a@b"); !errors.Is(err, contatos.ErrJaExiste) {
		t.Errorf("adicionar de novo devolveu %v; a causa deve ser ErrJaExiste", err)
	}
	for _, linha := range []string{"", "voar", "listar;x", "remover"} {
		if _, err := comandos.Executar(a, linha); !errors.Is(err, comandos.ErrInvalido) {
			t.Errorf("Executar(%q) devolveu %v; o certo e ErrInvalido", linha, err)
		}
	}
}

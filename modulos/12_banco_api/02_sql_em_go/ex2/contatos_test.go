package contatos

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestContatos(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "c.db")
	c, err := Abrir(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	ana, err := c.Incluir("Ana", "ana@x.com")
	if err != nil || ana != (Contato{1, "Ana", "ana@x.com"}) {
		t.Fatalf("Incluir devolveu %+v e %v", ana, err)
	}
	rui, _ := c.Incluir("Rui d'Avila", "rui@x.com")
	if _, err := c.Incluir("Outra", "ANA@x.com"); !errors.Is(err, ErrRepetido) {
		t.Errorf("Incluir com um email repetido devolveu %v", err)
	}
	if r, err := c.Buscar(rui.ID); r != rui || err != nil {
		t.Errorf("Buscar devolveu %+v e %v; o certo e %+v", r, err, rui)
	}
	rui.Nome, rui.Email = "Rui", "r@x.com"
	if err := c.Mudar(rui); err != nil {
		t.Errorf("Mudar devolveu %v", err)
	}
	if err := c.Mudar(Contato{rui.ID, "Rui", "Ana@X.com"}); !errors.Is(err, ErrRepetido) {
		t.Errorf("Mudar para um email repetido devolveu %v", err)
	}
	if err := c.Mudar(Contato{99, "x", "x"}); !errors.Is(err, ErrNaoExiste) {
		t.Errorf("Mudar o contato 99 devolveu %v", err)
	}
	if err := c.Apagar(ana.ID); err != nil {
		t.Errorf("Apagar devolveu %v", err)
	}
	if err := c.Apagar(ana.ID); !errors.Is(err, ErrNaoExiste) {
		t.Errorf("Apagar de novo devolveu %v", err)
	}
	if err := c.Fechar(); err != nil {
		t.Errorf("Fechar devolveu %v", err)
	}
	if _, err := c.Buscar(rui.ID); err == nil || errors.Is(err, ErrNaoExiste) {
		t.Errorf("com o banco fechado, Buscar devolveu %v; o certo e o erro do banco", err)
	}
	if c, err = Abrir(arquivo); err != nil {
		t.Fatalf("abrir de novo devolveu %v", err)
	}
	defer c.Fechar()
	if r, err := c.Buscar(rui.ID); r != rui || err != nil {
		t.Errorf("depois de reabrir, Buscar devolveu %+v e %v", r, err)
	}
	if _, err := c.Buscar(ana.ID); !errors.Is(err, ErrNaoExiste) {
		t.Errorf("Buscar um apagado devolveu %v", err)
	}
}

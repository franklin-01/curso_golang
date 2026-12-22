package contas_test

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"exemplo.com/financas/contas"
)

func senhas(t *testing.T) *contas.Senhas {
	t.Helper()
	s, err := contas.NovasSenhas(bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestNome(t *testing.T) {
	for nome, certo := range map[string]error{"Ana_1 ": nil, "ab": contas.ErrNome, "a b c": contas.ErrNome, "joão": contas.ErrNome, strings.Repeat("a", 21): contas.ErrNome} {
		if err := contas.ValidarNome(contas.Normalizar(nome)); !errors.Is(err, certo) {
			t.Errorf("ValidarNome(%q) = %v; esperado %v", nome, err, certo)
		}
	}
}

func TestConferir(t *testing.T) {
	s := senhas(t)
	hash, err := s.Gerar("cavalo na chuva")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		hash, senha string
		certo       error
	}{{hash, "cavalo na chuva", nil}, {hash, "outra", contas.ErrLogin}, {"", "ninguem usa esta senha", contas.ErrLogin}} {
		if err := s.Conferir(c.hash, c.senha); !errors.Is(err, c.certo) {
			t.Errorf("Conferir(%q) = %v; esperado %v", c.senha, err, c.certo)
		}
	}
}

func TestSenhasRecusadas(t *testing.T) {
	for _, senha := range []string{"123456789", strings.Repeat("a", 73)} {
		if _, err := senhas(t).Gerar(senha); !errors.Is(err, contas.ErrSenha) {
			t.Errorf("Gerar com %d bytes = %v; esperado ErrSenha", len(senha), err)
		}
	}
}

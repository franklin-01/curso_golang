package senha

import (
	"errors"
	"strings"
	"testing"
)

func TestValidar(t *testing.T) {
	for _, c := range []struct {
		nome, senha string
		erro        error
	}{
		{"ana", "abcdefghij", nil}, {"ana", "abcdefghi", ErrCurta}, {"ana", "ãããããããã", ErrCurta}, {"ana", "ãããããããããã", nil},
		{"ana", strings.Repeat("a", 72), nil}, {"ana", strings.Repeat("a", 73), ErrLonga}, {"ana", strings.Repeat("ã", 37), ErrLonga},
		{"ana", "Senha12345", ErrComum}, {"ana", "1234567890", ErrComum}, {"mariadasilva", "MariaDaSilva", ErrComum},
	} {
		if err := Validar(c.nome, c.senha); !errors.Is(err, c.erro) {
			t.Errorf("Validar(%q, %q) devolveu %v; o certo e %v", c.nome, c.senha, err, c.erro)
		}
	}
}

func TestGerarEConferir(t *testing.T) {
	a, err := Gerar("um cavalo na chuva")
	if err != nil || !strings.HasPrefix(a, "$2a$10$") {
		t.Fatalf("Gerar devolveu %q e %v; o certo e um texto do bcrypt, com custo 10", a, err)
	}
	if b, _ := Gerar("um cavalo na chuva"); a == b {
		t.Errorf("a mesma senha gerou dois textos iguais")
	}
	if ok, err := Conferir(a, "um cavalo na chuva"); !ok || err != nil {
		t.Errorf("a senha certa devolveu %v e %v", ok, err)
	}
	if ok, err := Conferir(a, "um cavalo na Chuva"); ok || err != nil {
		t.Errorf("a senha errada devolveu %v e %v; o certo e false, sem erro", ok, err)
	}
	if ok, err := Conferir("estragado", "x"); ok || err == nil {
		t.Errorf("um hash estragado devolveu %v e %v; o certo e um erro", ok, err)
	}
	if _, err := Gerar(strings.Repeat("a", 73)); err == nil {
		t.Errorf("Gerar aceitou 73 bytes")
	}
}

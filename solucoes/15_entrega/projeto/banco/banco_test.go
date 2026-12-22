package banco_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"exemplo.com/mural/banco"
	"exemplo.com/mural/contas"
	"exemplo.com/mural/mural"
)

type bancada struct {
	*banco.Banco
	t        *testing.T
	hora     time.Time
	ana, bia contas.Conta
}

func nova(t *testing.T) *bancada {
	t.Helper()
	b := &bancada{t: t, hora: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	var err error
	if b.Banco, err = banco.Abrir(filepath.Join(t.TempDir(), "m.db"), func() time.Time { return b.hora }); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	var err1, err2 error
	b.ana, err1 = b.CriarConta(t.Context(), "ana", "h1")
	b.bia, err2 = b.CriarConta(t.Context(), "bia", "h2")
	if err := errors.Join(err1, err2); err != nil {
		t.Fatal(err)
	}
	return b
}

func (b *bancada) sessao(c contas.Conta) string {
	b.t.Helper()
	codigo, err := b.CriarSessao(b.t.Context(), c.ID)
	if err != nil {
		b.t.Fatal(err)
	}
	return codigo
}

func (b *bancada) vale(codigo string, certo bool) {
	b.t.Helper()
	_, err := b.Sessao(b.t.Context(), codigo)
	if certo && err != nil || !certo && !errors.Is(err, banco.ErrSessao) {
		b.t.Errorf("Sessao = %v; esperado que valha = %v", err, certo)
	}
}

func TestContas(t *testing.T) {
	b := nova(t)
	if _, err := b.CriarConta(t.Context(), "ana", "x"); !errors.Is(err, contas.ErrExiste) {
		t.Errorf("CriarConta repetida = %v; esperado ErrExiste", err)
	}
	if c, hash, err := b.Conta(t.Context(), "bia"); c != b.bia || hash != "h2" || err != nil {
		t.Errorf("Conta = %+v, %q, %v", c, hash, err)
	}
	if _, _, err := b.Conta(t.Context(), "leo"); !errors.Is(err, contas.ErrNaoExiste) {
		t.Errorf("Conta = %v; esperado ErrNaoExiste", err)
	}
}

func TestAdmin(t *testing.T) {
	b := nova(t)
	if err := b.TornarAdmin(t.Context(), "Ana"); err != nil {
		t.Fatal(err)
	}
	if c, _, _ := b.Conta(t.Context(), "ana"); !c.Admin {
		t.Error("a ana nao virou administradora")
	}
	if err := b.TornarAdmin(t.Context(), "leo"); !errors.Is(err, contas.ErrNaoExiste) {
		t.Errorf("TornarAdmin = %v; esperado ErrNaoExiste", err)
	}
}

func TestRecados(t *testing.T) {
	b := nova(t)
	for _, texto := range []string{"um", "dois", "tres"} {
		if err := b.IncluirRecado(t.Context(), b.ana.ID, texto); err != nil {
			t.Fatal(err)
		}
	}
	lista, total, err := b.Recados(t.Context(), "", 2, 2)
	if err != nil || total != 3 || len(lista) != 1 || lista[0].Texto != "um" || lista[0].Autor != "ana" || !lista[0].Criado.Equal(b.hora) {
		t.Errorf("Recados = %+v, %d, %v", lista, total, err)
	}
	if lista, total, _ := b.Recados(t.Context(), "DOI", 1, 5); total != 1 || lista[0].ID != 2 {
		t.Errorf("a busca trouxe %+v", lista)
	}
	if err := b.ApagarRecado(t.Context(), 2); err != nil {
		t.Error(err)
	}
	_, err = b.Recado(t.Context(), 2)
	if !errors.Is(err, mural.ErrNaoExiste) || !errors.Is(b.ApagarRecado(t.Context(), 2), mural.ErrNaoExiste) {
		t.Errorf("Recado apagado = %v; esperado ErrNaoExiste", err)
	}
}

func TestSessaoVence(t *testing.T) {
	b := nova(t)
	c := b.sessao(b.ana)
	b.hora = b.hora.Add(6 * 24 * time.Hour)
	b.vale(c, true)
	b.hora = b.hora.Add(6 * 24 * time.Hour)
	b.vale(c, true)
	b.hora = b.hora.Add(7 * 24 * time.Hour)
	b.vale(c, false)
}

func TestEncerrarSessao(t *testing.T) {
	b := nova(t)
	c := b.sessao(b.ana)
	if err := b.EncerrarSessao(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	b.vale(c, false)
}

func TestTrocarSenhaEncerraAsOutras(t *testing.T) {
	b := nova(t)
	fica, sai, bia := b.sessao(b.ana), b.sessao(b.ana), b.sessao(b.bia)
	if err := b.TrocarSenha(t.Context(), b.ana.ID, "novo", fica); err != nil {
		t.Fatal(err)
	}
	b.vale(fica, true)
	b.vale(sai, false)
	b.vale(bia, true)
	if _, hash, _ := b.Conta(t.Context(), "ana"); hash != "novo" {
		t.Errorf("o hash ficou %q", hash)
	}
}

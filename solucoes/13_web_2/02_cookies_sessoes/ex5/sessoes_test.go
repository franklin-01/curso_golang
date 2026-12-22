package sessoes_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"sessoes"
)

type bancada struct {
	*sessoes.Sessoes
	t    *testing.T
	hora time.Time
}

func nova(t *testing.T) *bancada {
	t.Helper()
	b := &bancada{t: t, hora: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	var err error
	b.Sessoes, err = sessoes.Abrir(filepath.Join(t.TempDir(), "s.db"), func() time.Time { return b.hora })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	return b
}

func (b *bancada) criar(usuario string) string {
	b.t.Helper()
	codigo, err := b.Criar(b.t.Context(), usuario)
	if err != nil {
		b.t.Fatal(err)
	}
	return codigo
}

// deve confere o dono do codigo; "" quer dizer que nao vale.
func (b *bancada) deve(codigo, usuario string) {
	b.t.Helper()
	u, err := b.Usuario(b.t.Context(), codigo)
	if u != usuario || (usuario == "") != errors.Is(err, sessoes.ErrSessao) {
		b.t.Errorf("Usuario = %q, %v; esperado %q", u, err, usuario)
	}
}

func TestCriar(t *testing.T) {
	b := nova(t)
	b.deve(b.criar("ana"), "ana")
	b.deve("inventado", "")
}

func TestVenceSemUso(t *testing.T) {
	b := nova(t)
	c := b.criar("ana")
	b.hora = b.hora.Add(30 * time.Minute)
	b.deve(c, "")
}

func TestRenova(t *testing.T) {
	b := nova(t)
	c := b.criar("ana")
	for range 3 {
		b.hora = b.hora.Add(20 * time.Minute)
		b.deve(c, "ana")
	}
}

func TestVenceEm24Horas(t *testing.T) {
	b := nova(t)
	c := b.criar("ana")
	for range 71 {
		b.hora = b.hora.Add(20 * time.Minute)
		b.deve(c, "ana")
	}
	b.hora = b.hora.Add(20 * time.Minute)
	b.deve(c, "")
}

func TestEncerrar(t *testing.T) {
	b := nova(t)
	c, outra := b.criar("ana"), b.criar("ana")
	if err := b.Encerrar(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	b.deve(c, "")
	b.deve(outra, "ana")
}

func TestEncerrarOutras(t *testing.T) {
	b := nova(t)
	c, outra, bia := b.criar("ana"), b.criar("ana"), b.criar("bia")
	if n, err := b.EncerrarOutras(t.Context(), c); n != 1 || err != nil {
		t.Errorf("EncerrarOutras = %d, %v; esperado 1", n, err)
	}
	b.deve(c, "ana")
	b.deve(outra, "")
	b.deve(bia, "bia")
}

func TestEncerrarOutrasInvalida(t *testing.T) {
	if _, err := nova(t).EncerrarOutras(t.Context(), "x"); !errors.Is(err, sessoes.ErrSessao) {
		t.Errorf("EncerrarOutras = %v; esperado ErrSessao", err)
	}
}

func TestLimpar(t *testing.T) {
	b := nova(t)
	b.criar("ana")
	b.hora = b.hora.Add(time.Hour)
	c := b.criar("bia")
	if n, err := b.Limpar(t.Context()); n != 1 || err != nil {
		t.Errorf("Limpar = %d, %v; esperado 1", n, err)
	}
	b.deve(c, "bia")
}

package banco_test

import (
	"os"
	"testing"
	"time"

	"exemplo.com/financas/banco"
)

func TestCopiarERecuperar(t *testing.T) {
	b, pasta := nova(t), t.TempDir()
	for range 3 {
		b.hora = b.hora.Add(time.Minute)
		if _, err := b.Copiar(t.Context(), pasta, 2); err != nil {
			t.Fatal(err)
		}
	}
	if lista, err := os.ReadDir(pasta); len(lista) != 2 || err != nil {
		t.Errorf("ha %d copias, %v; esperado 2", len(lista), err)
	}
	b.hora = b.hora.Add(time.Minute)
	arquivo, err := b.Copiar(t.Context(), pasta, 0)
	if err != nil {
		t.Fatal(err)
	}
	outro, err := banco.Abrir(arquivo, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer outro.Fechar()
	if c, _, err := outro.Conta(t.Context(), "bia"); c != b.bia || err != nil {
		t.Errorf("na copia, a bia e %+v, %v", c, err)
	}
}

func TestConferirBanco(t *testing.T) {
	b := nova(t)
	if err := b.Conferir(t.Context()); err != nil {
		t.Errorf("Conferir = %v", err)
	}
	b.Fechar()
	if err := b.Conferir(t.Context()); err == nil {
		t.Error("com o banco fechado, Conferir nao deu erro")
	}
}

func TestLimparSessoes(t *testing.T) {
	b := nova(t)
	velha := b.sessao(b.ana)
	b.hora = b.hora.Add(6 * 24 * time.Hour)
	atual := b.sessao(b.bia)
	b.hora = b.hora.Add(2 * 24 * time.Hour)
	if err := b.LimparSessoes(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.hora = b.hora.Add(-2 * 24 * time.Hour) // a velha valeria, se existisse
	b.vale(velha, false)
	b.vale(atual, true)
}

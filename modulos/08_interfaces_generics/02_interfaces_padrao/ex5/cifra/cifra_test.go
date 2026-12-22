package cifra_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"cesar/cifra"
)

func TestLeitor(t *testing.T) {
	for _, c := range []struct {
		texto string
		passo int
		certo string
	}{{"abc xyz ABC XYZ", 3, "def abc DEF ABC"}, {"def", -3, "abc"}, {"abz", 27, "bca"}, {"abc", -52, "abc"}, {"é1@[`{", 5, "é1@[`{"}} {
		r, err := io.ReadAll(cifra.NovoLeitor(iotest.OneByteReader(strings.NewReader(c.texto)), c.passo))
		if string(r) != c.certo || err != nil {
			t.Errorf("com passo %d, %q virou %q e o erro foi %v; o certo e %q", c.passo, c.texto, r, err, c.certo)
		}
	}
	r, _ := io.ReadAll(cifra.NovoLeitor(iotest.DataErrReader(strings.NewReader("abc")), 1))
	if string(r) != "bcd" {
		t.Errorf("quando os ultimos bytes chegam junto com o io.EOF, o resultado foi %q; o certo e \"bcd\"", r)
	}
	erro := errors.New("x")
	if _, err := io.ReadAll(cifra.NovoLeitor(iotest.ErrReader(erro), 1)); !errors.Is(err, erro) {
		t.Errorf("o erro da origem nao chegou: %v", err)
	}
}

func TestEscritor(t *testing.T) {
	var s strings.Builder
	p := []byte("Zebra")
	n, err := cifra.NovoEscritor(&s, 1).Write(p)
	if n != 5 || err != nil || s.String() != "Afcsb" {
		t.Errorf("Write devolveu %d e %v, e escreveu %q", n, err, s.String())
	}
	if string(p) != "Zebra" {
		t.Errorf("Write mudou o slice recebido para %q", p)
	}
}

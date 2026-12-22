package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type quebrado struct{}

func (quebrado) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestMaisLonga(t *testing.T) {
	for _, c := range []struct {
		texto, linha string
		numero       int
	}{{"", "", 0}, {"a\nbb\ncc\n", "bb", 2}, {"ãéí\nabcd\n", "abcd", 2}, {"\n\n", "", 1}} {
		linha, n, err := maisLonga(strings.NewReader(c.texto))
		if linha != c.linha || n != c.numero || err != nil {
			t.Errorf("maisLonga(%q) devolveu %q, %d e %v; o certo e %q, %d e nil", c.texto, linha, n, err, c.linha, c.numero)
		}
	}
	if _, _, err := maisLonga(quebrado{}); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("com erro na leitura, maisLonga devolveu %v", err)
	}
}

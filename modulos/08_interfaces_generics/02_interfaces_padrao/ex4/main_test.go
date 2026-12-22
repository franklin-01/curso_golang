package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type semEspaco struct{}

func (semEspaco) Write([]byte) (int, error) { return 0, errors.New("disco cheio") }

func TestCensura(t *testing.T) {
	var s strings.Builder
	c := NovaCensura(&s, []string{"café", "x"})
	texto := "café xx Café"
	n, err := io.WriteString(c, texto)
	if n != len(texto) || err != nil {
		t.Errorf("Write devolveu %d e %v; o certo e %d (o tamanho recebido) e nil", n, err, len(texto))
	}
	c.Write([]byte(" x"))
	if s.String() != "**** ** Café *" {
		t.Errorf("chegou ao destino: %q", s.String())
	}
	if m := c.Escondidas(); m["café"] != 1 || m["x"] != 3 {
		t.Errorf("Escondidas devolveu %v", m)
	}
	if _, err := NovaCensura(semEspaco{}, nil).Write([]byte("a")); err == nil {
		t.Errorf("o erro do destino foi ignorado")
	}
}

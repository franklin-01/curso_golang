package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Contador conta os bytes que passam por ele.
type Contador struct {
	destino io.Writer
	Total   int
}

func (c *Contador) Write(p []byte) (int, error) {
	n, err := c.destino.Write(p)
	c.Total += n
	return n, err
}

func receita(w io.Writer) {
	fmt.Fprintln(w, "Bolo de fuba")
	fmt.Fprintln(w, "- 2 ovos")
	fmt.Fprintln(w, "- 1 xicara de fuba")
}

func main() {
	c := &Contador{destino: os.Stdout}
	receita(c)
	fmt.Println("Bytes mostrados:", c.Total)

	var texto strings.Builder
	receita(io.MultiWriter(&texto, io.Discard))
	fmt.Println("Linhas no texto:", strings.Count(texto.String(), "\n"))

	n, err := io.Copy(os.Stdout, io.LimitReader(strings.NewReader("abcdefgh\n"), 3))
	fmt.Println("", n, err)
}

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
)

// Censura troca palavras proibidas por asteriscos.
type Censura struct {
	destino    io.Writer
	proibidas  []string
	escondidas map[string]int
}

func NovaCensura(destino io.Writer, proibidas []string) *Censura {
	return &Censura{destino: destino, proibidas: proibidas, escondidas: make(map[string]int)}
}

func (c *Censura) Write(p []byte) (int, error) {
	texto := string(p)
	for _, palavra := range c.proibidas {
		if n := strings.Count(texto, palavra); n > 0 {
			c.escondidas[palavra] += n
			estrelas := strings.Repeat("*", utf8.RuneCountInString(palavra))
			texto = strings.ReplaceAll(texto, palavra, estrelas)
		}
	}
	if _, err := io.WriteString(c.destino, texto); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (c *Censura) Escondidas() map[string]int {
	return c.escondidas
}

func main() {
	c := NovaCensura(os.Stdout, []string{"segredo", "café"})
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		fmt.Fprintln(c, leitor.Text())
	}

	var palavras []string
	for palavra := range c.Escondidas() {
		palavras = append(palavras, palavra)
	}
	slices.Sort(palavras)
	for _, palavra := range palavras {
		fmt.Printf("%s: %d\n", palavra, c.Escondidas()[palavra])
	}
}

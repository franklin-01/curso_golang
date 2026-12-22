package main

import (
	"fmt"
	"os"
	"strings"
)

type Contagem struct {
	Linhas, Palavras, Bytes int
}

func (c *Contagem) Somar(outra Contagem) {
	c.Linhas += outra.Linhas
	c.Palavras += outra.Palavras
	c.Bytes += outra.Bytes
}

func (c Contagem) Mostrar(nome string) {
	fmt.Printf("%7d%7d%7d %s\n", c.Linhas, c.Palavras, c.Bytes, nome)
}

func contar(arquivo string) (Contagem, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return Contagem{}, err
	}
	texto := string(dados)
	return Contagem{
		Linhas:   strings.Count(texto, "\n"),
		Palavras: len(strings.Fields(texto)),
		Bytes:    len(dados),
	}, nil
}

func main() {
	arquivos := os.Args[1:]
	if len(arquivos) == 0 {
		fmt.Fprintln(os.Stderr, "Uso: contar ARQUIVO...")
		os.Exit(2)
	}
	var total Contagem
	falhou := false
	for _, arquivo := range arquivos {
		c, err := contar(arquivo)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Erro:", err)
			falhou = true
			continue
		}
		c.Mostrar(arquivo)
		total.Somar(c)
	}
	if len(arquivos) > 1 {
		total.Mostrar("total")
	}
	if falhou {
		os.Exit(1)
	}
}

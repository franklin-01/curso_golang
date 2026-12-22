package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"cesar/cifra"
)

func executar(arquivo string, passo int) error {
	var origem io.Reader = os.Stdin
	if arquivo != "" {
		f, err := os.Open(arquivo)
		if err != nil {
			return err
		}
		defer f.Close()
		origem = f
	}
	_, err := io.Copy(os.Stdout, cifra.NovoLeitor(origem, passo))
	return err
}

func main() {
	passo := flag.Int("passo", 13, "quantas posicoes avancar")
	decifrar := flag.Bool("decifrar", false, "desfaz a cifra")
	flag.Parse()
	if flag.NArg() > 1 {
		fmt.Fprintln(os.Stderr, "Uso: cesar [-passo N] [-decifrar] [ARQUIVO]")
		os.Exit(2)
	}
	if *decifrar {
		*passo = -*passo
	}
	if err := executar(flag.Arg(0), *passo); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}

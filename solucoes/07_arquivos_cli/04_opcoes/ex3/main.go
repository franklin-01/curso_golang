package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

func mostrar(leitor *bufio.Scanner, inicio, linhas int, numerar bool) error {
	ultima := inicio + linhas - 1
	for n := 1; leitor.Scan(); n++ {
		if n < inicio {
			continue
		}
		if numerar {
			fmt.Printf("%4d  ", n)
		}
		fmt.Println(leitor.Text())
		if n == ultima {
			return nil
		}
	}
	return leitor.Err()
}

func espiar(arquivo string, inicio, linhas int, numerar bool) error {
	if arquivo == "" {
		return mostrar(bufio.NewScanner(os.Stdin), inicio, linhas, numerar)
	}
	f, err := os.Open(arquivo)
	if err != nil {
		return err
	}
	defer f.Close()
	return mostrar(bufio.NewScanner(f), inicio, linhas, numerar)
}

func main() {
	inicio := flag.Int("inicio", 1, "primeira linha a mostrar")
	linhas := flag.Int("linhas", 10, "quantas linhas mostrar")
	numerar := flag.Bool("numerar", false, "mostra o numero das linhas")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: espiar [opcoes] [ARQUIVO]")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() > 1 || *inicio < 1 || *linhas < 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := espiar(flag.Arg(0), *inicio, *linhas, *numerar); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}

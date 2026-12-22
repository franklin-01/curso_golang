package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func executar(args []string, entrada io.Reader, saida, erros io.Writer) int {
	fs := flag.NewFlagSet("somar", flag.ContinueOnError)
	fs.SetOutput(erros)
	media := fs.Bool("media", false, "mostra a media em vez da soma")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	soma, n := 0.0, 0
	leitor := bufio.NewScanner(entrada)
	for linha := 1; leitor.Scan(); linha++ {
		texto := strings.TrimSpace(leitor.Text())
		if texto == "" {
			continue
		}
		v, err := strconv.ParseFloat(texto, 64)
		if err != nil {
			fmt.Fprintf(erros, "Erro: linha %d: numero invalido: %q\n", linha, texto)
			return 1
		}
		soma += v
		n++
	}
	if *media {
		if n == 0 {
			fmt.Fprintln(erros, "Erro: nenhum numero")
			return 1
		}
		soma /= float64(n)
	}
	fmt.Fprintln(saida, soma)
	return 0
}

func main() {
	os.Exit(executar(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	media := flag.Bool("media", false, "mostra a media em vez da soma")
	flag.Parse()

	soma, n := 0.0, 0
	leitor := bufio.NewScanner(os.Stdin)
	for linha := 1; leitor.Scan(); linha++ {
		texto := strings.TrimSpace(leitor.Text())
		if texto == "" {
			continue
		}
		v, err := strconv.ParseFloat(texto, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro: linha %d: numero invalido: %q\n", linha, texto)
			os.Exit(1)
		}
		soma += v
		n++
	}
	if *media {
		if n == 0 {
			fmt.Fprintln(os.Stderr, "Erro: nenhum numero")
			os.Exit(1)
		}
		soma /= float64(n)
	}
	fmt.Println(soma)
}

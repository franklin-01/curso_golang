package main

import (
	"fmt"
	"os"
	"strconv"
)

func somar(textos []string) (float64, error) {
	soma := 0.0
	for _, texto := range textos {
		n, err := strconv.ParseFloat(texto, 64)
		if err != nil {
			return 0, fmt.Errorf("numero invalido: %q", texto)
		}
		soma += n
	}
	return soma, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: somar NUMERO...")
		os.Exit(2)
	}
	soma, err := somar(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	fmt.Println(soma)
}

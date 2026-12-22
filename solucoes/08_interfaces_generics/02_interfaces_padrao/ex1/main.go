package main

import (
	"fmt"
	"io"
	"os"
)

type Item struct {
	Nome       string
	Quantidade int
	Preco      int
}

func recibo(w io.Writer, itens []Item) {
	total := 0
	for _, i := range itens {
		subtotal := i.Quantidade * i.Preco
		fmt.Fprintf(w, "%s: %d x %d = %d\n", i.Nome, i.Quantidade, i.Preco, subtotal)
		total += subtotal
	}
	fmt.Fprintln(w, "Total:", total)
}

func main() {
	f, err := os.Create("recibo.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	recibo(io.MultiWriter(os.Stdout, f), []Item{{"cafe", 2, 15}, {"pao", 1, 8}})
	if err := f.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}

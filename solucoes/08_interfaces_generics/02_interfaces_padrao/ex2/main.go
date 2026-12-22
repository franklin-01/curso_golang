package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

func maisLonga(r io.Reader) (string, int, error) {
	maior, onde := "", 0
	leitor := bufio.NewScanner(r)
	for n := 1; leitor.Scan(); n++ {
		linha := leitor.Text()
		if onde == 0 || utf8.RuneCountInString(linha) > utf8.RuneCountInString(maior) {
			maior, onde = linha, n
		}
	}
	return maior, onde, leitor.Err()
}

func mostrar(nome string, r io.Reader) {
	linha, n, err := maisLonga(r)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	fmt.Printf("%s: linha %d: %s\n", nome, n, linha)
}

func main() {
	mostrar("Texto", strings.NewReader("um\ntres\nseis"))
	mostrar("Entrada", os.Stdin)
}

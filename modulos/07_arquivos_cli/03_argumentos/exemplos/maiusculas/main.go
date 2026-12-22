// O programa maiusculas mostra um arquivo em letras maiusculas.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func mostrar(arquivo string) error {
	f, err := os.Open(arquivo)
	if err != nil {
		return err
	}
	defer f.Close()

	leitor := bufio.NewScanner(f)
	for leitor.Scan() {
		fmt.Println(strings.ToUpper(leitor.Text()))
	}
	return leitor.Err()
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Uso: maiusculas ARQUIVO")
		os.Exit(2)
	}
	if err := mostrar(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}

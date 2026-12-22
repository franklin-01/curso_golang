package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func procurar(leitor *bufio.Scanner, texto, prefixo string) (int, error) {
	texto = strings.ToLower(texto)
	achadas := 0
	for numero := 1; leitor.Scan(); numero++ {
		linha := leitor.Text()
		if strings.Contains(strings.ToLower(linha), texto) {
			fmt.Printf("%s%d: %s\n", prefixo, numero, linha)
			achadas++
		}
	}
	return achadas, leitor.Err()
}

func procurarArquivo(arquivo, texto string) (int, error) {
	f, err := os.Open(arquivo)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n, err := procurar(bufio.NewScanner(f), texto, arquivo+":")
	if err != nil {
		return n, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return n, nil
}

func executar(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Uso: procurar TEXTO [ARQUIVO...]")
		return 2
	}
	texto, arquivos := args[0], args[1:]

	total := 0
	falhou := false
	avisar := func(n int, err error) {
		total += n
		if err != nil {
			fmt.Fprintln(os.Stderr, "Erro:", err)
			falhou = true
		}
	}

	if len(arquivos) == 0 {
		avisar(procurar(bufio.NewScanner(os.Stdin), texto, ""))
	}
	for _, arquivo := range arquivos {
		avisar(procurarArquivo(arquivo, texto))
	}

	switch {
	case falhou:
		return 2
	case total == 0:
		return 1
	}
	return 0
}

func main() {
	os.Exit(executar(os.Args[1:]))
}

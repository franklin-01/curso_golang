package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sync"
)

type resultado struct {
	palavras int
	err      error
}

func contarPalavras(r io.Reader) (int, error) {
	leitor := bufio.NewScanner(r)
	leitor.Split(bufio.ScanWords)
	n := 0
	for leitor.Scan() {
		n++
	}
	return n, leitor.Err()
}

func contarArquivo(nome string) resultado {
	f, err := os.Open(nome)
	if err != nil {
		return resultado{err: err}
	}
	defer f.Close()
	n, err := contarPalavras(f)
	return resultado{palavras: n, err: err}
}

func main() {
	nomes := os.Args[1:]
	if len(nomes) == 0 {
		fmt.Fprintln(os.Stderr, "Uso: contar ARQUIVO...")
		os.Exit(2)
	}

	resultados := make([]resultado, len(nomes))
	var wg sync.WaitGroup
	for i, nome := range nomes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resultados[i] = contarArquivo(nome)
		}()
	}
	wg.Wait()

	total, codigo := 0, 0
	for i, r := range resultados {
		if r.err != nil {
			fmt.Fprintln(os.Stderr, "Erro:", r.err)
			codigo = 1
			continue
		}
		fmt.Printf("%s: %d\n", nomes[i], r.palavras)
		total += r.palavras
	}
	fmt.Println("Total:", total)
	os.Exit(codigo)
}

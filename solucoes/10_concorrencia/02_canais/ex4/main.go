package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
)

func lerLinhas(r io.Reader) <-chan string {
	linhas := make(chan string)
	go func() {
		defer close(linhas)
		leitor := bufio.NewScanner(r)
		for leitor.Scan() {
			linhas <- leitor.Text()
		}
	}()
	return linhas
}

func separar(linhas <-chan string, n int) <-chan string {
	palavras := make(chan string)
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for linha := range linhas {
				for _, p := range strings.Fields(strings.ToLower(linha)) {
					if p = strings.Trim(p, ".,;:!?"); p != "" {
						palavras <- p
					}
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(palavras)
	}()
	return palavras
}

func contar(palavras <-chan string) map[string]int {
	contagem := make(map[string]int)
	for p := range palavras {
		contagem[p]++
	}
	return contagem
}

func main() {
	contagem := contar(separar(lerLinhas(os.Stdin), 4))
	var palavras []string
	for p := range contagem {
		palavras = append(palavras, p)
	}
	slices.Sort(palavras)
	for _, p := range palavras {
		fmt.Printf("%s: %d\n", p, contagem[p])
	}
}

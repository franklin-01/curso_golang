package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maximoDaLista = 5

func palavras(linha string) []string {
	var lista []string
	var atual strings.Builder
	guardar := func() {
		if atual.Len() > 0 {
			lista = append(lista, atual.String())
			atual.Reset()
		}
	}
	for _, r := range linha {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			atual.WriteRune(unicode.ToLower(r))
		} else {
			guardar()
		}
	}
	guardar()
	return lista
}

func contar(lista []string) map[string]int {
	contagem := make(map[string]int)
	for _, p := range lista {
		contagem[p]++
	}
	return contagem
}

func maisFrequentes(contagem map[string]int, n int) []string {
	var lista []string
	for p := range contagem {
		lista = append(lista, p)
	}
	slices.SortFunc(lista, func(a, b string) int {
		if contagem[a] != contagem[b] {
			return contagem[b] - contagem[a]
		}
		return strings.Compare(a, b)
	})
	if n > len(lista) {
		n = len(lista)
	}
	return lista[:n]
}

func maisLonga(lista []string) string {
	longa := ""
	for _, p := range lista {
		if utf8.RuneCountInString(p) > utf8.RuneCountInString(longa) {
			longa = p
		}
	}
	return longa
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	linhas, caracteres := 0, 0
	var todas []string
	for leitor.Scan() {
		linhas++
		caracteres += utf8.RuneCountInString(leitor.Text())
		todas = append(todas, palavras(leitor.Text())...)
	}
	if len(todas) == 0 {
		fmt.Println("Texto vazio")
		return
	}

	contagem := contar(todas)
	fmt.Println("Linhas:", linhas)
	fmt.Println("Palavras:", len(todas))
	fmt.Println("Palavras diferentes:", len(contagem))
	fmt.Println("Caracteres:", caracteres)
	fmt.Println("Palavra mais longa:", maisLonga(todas))
	fmt.Println("Mais frequentes:")
	for i, p := range maisFrequentes(contagem, maximoDaLista) {
		n := contagem[p]
		fmt.Printf("%3d. %-10s%3d  %s\n", i+1, p, n, strings.Repeat("*", n))
	}
}

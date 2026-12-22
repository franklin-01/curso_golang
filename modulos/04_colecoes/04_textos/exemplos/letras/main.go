package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func iniciais(nome string) string {
	var b strings.Builder
	for _, parte := range strings.Split(nome, " ") {
		for _, letra := range parte {
			b.WriteRune(unicode.ToUpper(letra))
			b.WriteString(".")
			break // so a primeira letra
		}
	}
	return b.String()
}

func main() {
	nome := "  joão da silva "
	nome = strings.TrimSpace(nome)

	fmt.Println("Nome:", strings.ToUpper(nome))
	fmt.Println("Bytes:", len(nome))
	fmt.Println("Caracteres:", utf8.RuneCountInString(nome))
	fmt.Println("Iniciais:", iniciais(nome))
	fmt.Println(strings.Repeat("-", 20))
}

package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

func limpar(texto string) string {
	var b strings.Builder
	for _, r := range texto {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func inverter(texto string) string {
	letras := []rune(texto)
	slices.Reverse(letras)
	return string(letras)
}

func ehPalindromo(texto string) bool {
	limpo := limpar(texto)
	return limpo != "" && limpo == inverter(limpo)
}

func main() {
	for _, texto := range []string{"Ovo", "A base do teto desaba", "Golang", "..."} {
		fmt.Printf("%s: %v\n", texto, ehPalindromo(texto))
	}
}

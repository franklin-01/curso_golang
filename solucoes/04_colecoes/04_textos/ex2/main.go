package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func analisar(texto string) (letras, digitos, vogais int) {
	for _, r := range texto {
		if unicode.IsLetter(r) {
			letras++
		}
		if unicode.IsDigit(r) {
			digitos++
		}
		if strings.ContainsRune("aeiouAEIOU", r) {
			vogais++
		}
	}
	return letras, digitos, vogais
}

func main() {
	var palavra string
	fmt.Print("Palavra: ")
	fmt.Scan(&palavra)

	letras, digitos, vogais := analisar(palavra)
	fmt.Println("Caracteres:", utf8.RuneCountInString(palavra))
	fmt.Println("Letras:", letras)
	fmt.Println("Digitos:", digitos)
	fmt.Println("Vogais:", vogais)
}

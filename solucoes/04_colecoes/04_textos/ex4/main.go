package main

import (
	"fmt"
	"strings"
)

func cifrar(texto string, chave int) string {
	passo := rune((chave%26 + 26) % 26)
	var b strings.Builder
	for _, r := range texto {
		switch {
		case r >= 'a' && r <= 'z':
			r = 'a' + (r-'a'+passo)%26
		case r >= 'A' && r <= 'Z':
			r = 'A' + (r-'A'+passo)%26
		}
		b.WriteRune(r)
	}
	return b.String()
}

func decifrar(texto string, chave int) string {
	return cifrar(texto, -chave)
}

func main() {
	var operacao, palavra string
	var chave int
	fmt.Print("Operacao: ")
	fmt.Scan(&operacao)
	fmt.Print("Chave: ")
	fmt.Scan(&chave)
	fmt.Print("Palavra: ")
	fmt.Scan(&palavra)

	switch operacao {
	case "c":
		fmt.Println("Resultado:", cifrar(palavra, chave))
	case "d":
		fmt.Println("Resultado:", decifrar(palavra, chave))
	default:
		fmt.Println("Operacao invalida")
	}
}

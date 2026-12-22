package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func tem(texto string, condicao func(rune) bool) bool {
	for _, r := range texto {
		if condicao(r) {
			return true
		}
	}
	return false
}

func ehSimbolo(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

func temRepeticao(texto string) bool {
	letras := []rune(texto)
	for i := 0; i < len(letras)-2; i++ {
		if letras[i] == letras[i+1] && letras[i] == letras[i+2] {
			return true
		}
	}
	return false
}

func temProibida(texto string) bool {
	texto = strings.ToLower(texto)
	for _, palavra := range []string{"senha", "admin", "123"} {
		if strings.Contains(texto, palavra) {
			return true
		}
	}
	return false
}

func problemas(senha string) []string {
	var lista []string
	if utf8.RuneCountInString(senha) < 8 {
		lista = append(lista, "tem menos de 8 caracteres")
	}
	if !tem(senha, unicode.IsUpper) {
		lista = append(lista, "falta letra maiuscula")
	}
	if !tem(senha, unicode.IsLower) {
		lista = append(lista, "falta letra minuscula")
	}
	if !tem(senha, unicode.IsDigit) {
		lista = append(lista, "falta numero")
	}
	if !tem(senha, ehSimbolo) {
		lista = append(lista, "falta simbolo")
	}
	if temRepeticao(senha) {
		lista = append(lista, "tem 3 caracteres iguais seguidos")
	}
	if temProibida(senha) {
		lista = append(lista, "contem uma palavra proibida")
	}
	return lista
}

func main() {
	avaliadas, fortes := 0, 0
	for {
		var senha string
		fmt.Print("Senha: ")
		fmt.Scan(&senha)
		if senha == "sair" {
			break
		}
		avaliadas++
		lista := problemas(senha)
		if len(lista) == 0 {
			fortes++
			fmt.Println("Forte!")
			continue
		}
		fmt.Println("Fraca:")
		for _, p := range lista {
			fmt.Println("-", p)
		}
	}
	fmt.Println("Avaliadas:", avaliadas)
	fmt.Println("Fortes:", fortes)
}

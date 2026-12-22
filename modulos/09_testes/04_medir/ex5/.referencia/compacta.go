// Package compacta encurta textos com repeticoes: aaaab vira 4ab.
package compacta

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Os erros devolvidos pelo pacote.
var (
	ErrEntrada = errors.New("o texto tem digitos ou nao e UTF-8")
	ErrFormato = errors.New("texto compactado invalido")
)

const limite = 1000000

// Compactar troca as sequencias de caracteres iguais por numeros.
func Compactar(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", ErrEntrada
	}
	var b strings.Builder
	var atual rune
	n := 0
	escrever := func() {
		if n > 1 {
			b.WriteString(strconv.Itoa(n))
		}
		if n > 0 {
			b.WriteRune(atual)
		}
		n = 0
	}
	for _, r := range s {
		if r >= '0' && r <= '9' { // entrada
			return "", ErrEntrada
		}
		if r != atual || n == limite {
			escrever()
			atual = r
		}
		n++
	}
	escrever()
	return b.String(), nil
}

// Descompactar desfaz Compactar.
func Descompactar(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", ErrFormato
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			if n == 0 && r == '0' {
				return "", ErrFormato
			}
			n = n*10 + int(r-'0')
			if n > limite {
				return "", ErrFormato
			}
			continue
		}
		if n == 1 {
			return "", ErrFormato
		}
		b.WriteString(strings.Repeat(string(r), max(n, 1)))
		n = 0
	}
	if n > 0 { // sobra
		return "", ErrFormato
	}
	return b.String(), nil
}

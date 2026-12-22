// Package romano converte numeros romanos.
package romano

import (
	"errors"
	"strings"
)

// Os erros devolvidos pelo pacote.
var (
	ErrLimite   = errors.New("numero fora de 1 a 3999")
	ErrInvalido = errors.New("numero romano invalido")
)

type simbolo struct {
	valor int
	texto string
}

func simbolos() []simbolo {
	return []simbolo{
		{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
		{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
		{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
	}
}

// De escreve n em romano.
func De(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", ErrLimite
	}
	var s strings.Builder
	for _, simb := range simbolos() {
		for n >= simb.valor {
			s.WriteString(simb.texto)
			n -= simb.valor
		}
	}
	return s.String(), nil
}

// Para le um numero romano bem escrito.
func Para(s string) (int, error) {
	n, resto := 0, s
	for _, simb := range simbolos() {
		for strings.HasPrefix(resto, simb.texto) {
			n += simb.valor
			resto = resto[len(simb.texto):]
		}
	}
	if resto != "" {
		return 0, ErrInvalido
	}
	// So ha um jeito certo de escrever cada numero.
	if certo, _ := De(n); certo != s || s == "" {
		return 0, ErrInvalido
	}
	return n, nil
}

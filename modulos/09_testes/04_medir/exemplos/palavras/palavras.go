// Package palavras trabalha com textos.
package palavras

import "strings"

// Capitalizar poe a primeira letra de cada palavra em maiuscula.
func Capitalizar(s string) string {
	partes := strings.Fields(s)
	for i, p := range partes {
		letras := []rune(p)
		partes[i] = strings.ToUpper(string(letras[:1])) + string(letras[1:])
	}
	return strings.Join(partes, " ")
}

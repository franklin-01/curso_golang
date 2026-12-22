// Package inverso inverte textos.
package inverso

import (
	"strings"
	"unicode"
)

// Inverter devolve o texto de tras para a frente.
func Inverter(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func normalizar(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1 // descarta
		}
		return unicode.ToLower(r)
	}, s)
}

// Palindromo diz se o texto e igual ao inverso, sem contar espacos e
// maiusculas.
func Palindromo(s string) bool {
	n := normalizar(s)
	if n[0] != n[len(n)-1] {
		return false
	}
	return n == Inverter(n)
}

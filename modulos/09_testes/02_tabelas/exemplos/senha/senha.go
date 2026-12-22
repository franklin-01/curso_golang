// Package senha avalia senhas.
package senha

import (
	"os"
	"strings"
	"unicode"
)

// Problemas lista o que falta para a senha ser aceita.
func Problemas(s string) []string {
	var lista []string
	if len([]rune(s)) < 8 {
		lista = append(lista, "curta")
	}
	if !strings.ContainsFunc(s, unicode.IsDigit) {
		lista = append(lista, "sem numero")
	}
	return lista
}

// Proibida diz se a senha esta em um arquivo, com uma por linha.
func Proibida(s, arquivo string) (bool, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return false, err
	}
	for _, linha := range strings.Split(string(dados), "\n") {
		if linha != "" && linha == s {
			return true, nil
		}
	}
	return false, nil
}

// Package etiqueta arruma listas de etiquetas.
package etiqueta

import (
	"slices"
	"strings"
)

// Limpar devolve as etiquetas arrumadas, sem vazias nem repetidas.
func Limpar(lista []string) []string {
	resultado := []string{}
	for _, e := range lista {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" || slices.Contains(resultado, e) {
			continue
		}
		resultado = append(resultado, e)
	}
	return resultado
}

// Package contar conta as palavras diferentes de um texto.
package contar

import (
	"slices"
	"strings"
)

// ComSlice procura cada palavra em um slice.
func ComSlice(texto string) int {
	var vistas []string
	for _, p := range strings.Fields(texto) {
		if !slices.Contains(vistas, p) {
			vistas = append(vistas, p)
		}
	}
	return len(vistas)
}

// ComMap troca o slice por um map.
func ComMap(texto string) int {
	vistas := make(map[string]bool)
	for _, p := range strings.Fields(texto) {
		vistas[p] = true
	}
	return len(vistas)
}

// ComIterador nao cria o slice de palavras.
func ComIterador(texto string) int {
	vistas := make(map[string]struct{})
	for p := range strings.FieldsSeq(texto) {
		vistas[p] = struct{}{}
	}
	return len(vistas)
}

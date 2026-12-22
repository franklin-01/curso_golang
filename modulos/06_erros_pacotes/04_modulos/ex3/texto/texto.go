// Package texto enfeita textos para o terminal.
package texto

import (
	"strings"
	"unicode/utf8"
)

// Moldura devolve o texto dentro de uma caixa de tres linhas, sem o fim
// de linha depois da ultima.
func Moldura(t string) string {
	borda := "+" + strings.Repeat("-", utf8.RuneCountInString(t)+2) + "+"
	return borda + "\n| " + t + " |\n" + borda
}

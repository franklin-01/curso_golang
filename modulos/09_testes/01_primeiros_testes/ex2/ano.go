// Package ano responde perguntas sobre anos.
package ano

// Bissexto diz se o ano tem 366 dias.
func Bissexto(ano int) bool {
	return ano%4 == 0 && ano%100 != 0 || ano%400 == 0
}

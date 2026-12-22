// Package frete calcula o valor de uma entrega.
package frete

import "errors"

// ErrPeso indica um peso que nao e maior que zero.
var ErrPeso = errors.New("peso invalido")

// Calcular devolve o frete: 10 ate 5 kg e mais 2 por kg acima disso.
func Calcular(kg int) (int, error) {
	if kg <= 0 {
		return 0, ErrPeso
	}
	if kg <= 5 {
		return 10, nil
	}
	return 10 + (kg-5)*2, nil
}

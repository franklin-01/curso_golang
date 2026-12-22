// Package estatistica resume listas de numeros.
package estatistica

import (
	"errors"
	"slices"
)

// ErrVazio indica que a lista nao tem valores.
var ErrVazio = errors.New("nenhum valor")

// Media devolve a soma dos valores dividida pela quantidade.
func Media(valores []float64) (float64, error) {
	if len(valores) == 0 {
		return 0, ErrVazio
	}
	soma := 0.0
	for _, v := range valores {
		soma += v
	}
	return soma / float64(len(valores)), nil
}

// Mediana devolve o valor do meio. Com quantidade par, devolve a media
// dos dois do meio.
func Mediana(valores []float64) (float64, error) {
	if len(valores) == 0 {
		return 0, ErrVazio
	}
	copia := slices.Clone(valores)
	slices.Sort(copia)
	meio := len(copia) / 2
	if len(copia)%2 == 1 {
		return copia[meio], nil
	}
	return (copia[meio-1] + copia[meio]) / 2, nil
}

// Moda devolve o valor mais frequente. No empate, devolve o menor.
func Moda(valores []float64) (float64, error) {
	if len(valores) == 0 {
		return 0, ErrVazio
	}
	contagem := make(map[float64]int)
	for _, v := range valores {
		contagem[v]++
	}
	moda := valores[0]
	for v, n := range contagem {
		if n > contagem[moda] || (n == contagem[moda] && v < moda) {
			moda = v
		}
	}
	return moda, nil
}

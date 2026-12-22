// Package sequencias tem iteradores simples.
package sequencias

import "iter"

// Contar vai de de ate ate, de passo em passo.
func Contar(de, ate, passo int) iter.Seq[int] {
	return func(yield func(int) bool) {
		// complete
	}
}

// DoFim percorre s do ultimo para o primeiro.
func DoFim[T any](s []T) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		// complete
	}
}

// Repetir entrega os valores em ciclo, sem fim.
func Repetir[T any](valores ...T) iter.Seq[T] {
	return func(yield func(T) bool) {
		// complete
	}
}

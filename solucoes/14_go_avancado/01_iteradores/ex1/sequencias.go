// Package sequencias tem iteradores simples.
package sequencias

import "iter"

// Contar vai de de ate ate, de passo em passo.
func Contar(de, ate, passo int) iter.Seq[int] {
	return func(yield func(int) bool) {
		continua := func(i int) bool { return passo > 0 && i <= ate || passo < 0 && i >= ate }
		for i := de; continua(i); i += passo {
			if !yield(i) {
				return
			}
		}
	}
}

// DoFim percorre s do ultimo para o primeiro.
func DoFim[T any](s []T) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i := len(s) - 1; i >= 0; i-- {
			if !yield(i, s[i]) {
				return
			}
		}
	}
}

// Repetir entrega os valores em ciclo, sem fim.
func Repetir[T any](valores ...T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for len(valores) > 0 {
			for _, v := range valores {
				if !yield(v) {
					return
				}
			}
		}
	}
}

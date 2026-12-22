// Package encadear liga iteradores uns aos outros.
package encadear

import "iter"

// Transformar aplica f a cada valor.
func Transformar[A, B any](s iter.Seq[A], f func(A) B) iter.Seq[B] {
	return func(yield func(B) bool) {
		for v := range s {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// Filtrar deixa passar os valores em que f da true.
func Filtrar[T any](s iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if f(v) && !yield(v) {
				return
			}
		}
	}
}

// Primeiros entrega no maximo n valores.
func Primeiros[T any](s iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		faltam := n
		for v := range s {
			faltam--
			if !yield(v) || faltam == 0 {
				return
			}
		}
	}
}

// Pular ignora os n primeiros valores.
func Pular[T any](s iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		pulados := 0
		for v := range s {
			if pulados < n {
				pulados++
				continue
			}
			if !yield(v) {
				return
			}
		}
	}
}

// Enquanto para no primeiro valor em que f da false.
func Enquanto[T any](s iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if !f(v) || !yield(v) {
				return
			}
		}
	}
}

// Juntar percorre uma sequencia depois da outra.
func Juntar[T any](ss ...iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, s := range ss {
			for v := range s {
				if !yield(v) {
					return
				}
			}
		}
	}
}

// Numerar acompanha cada valor com a sua posicao.
func Numerar[T any](s iter.Seq[T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		i := 0
		for v := range s {
			if !yield(i, v) {
				return
			}
			i++
		}
	}
}

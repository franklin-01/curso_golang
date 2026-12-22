package main

import (
	"fmt"
	"iter"
	"slices"
)

// Fibonacci nao tem fim: quem usa decide quando parar.
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for {
			if !yield(a) {
				fmt.Println("(o for parou)")
				return
			}
			a, b = b, a+b
		}
	}
}

func Filtrar[T any](s iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if f(v) && !yield(v) {
				return
			}
		}
	}
}

func Primeiros[T any](s iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v := range s {
			if !yield(v) {
				return
			}
			if i++; i == n {
				return
			}
		}
	}
}

func main() {
	for n := range Fibonacci() {
		if n > 50 {
			break
		}
		fmt.Print(n, " ")
	}
	pares := Filtrar(Fibonacci(), func(n int) bool { return n%2 == 0 })
	fmt.Println(slices.Collect(Primeiros(pares, 8)))

	proximo, parar := iter.Pull(Fibonacci())
	defer parar()
	for range 3 {
		fmt.Println(proximo())
	}
}

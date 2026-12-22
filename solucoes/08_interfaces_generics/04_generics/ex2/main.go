package main

import "fmt"

func Filtrar[T any](lista []T, f func(T) bool) []T {
	var resultado []T
	for _, item := range lista {
		if f(item) {
			resultado = append(resultado, item)
		}
	}
	return resultado
}

func Mapear[A, B any](lista []A, f func(A) B) []B {
	resultado := make([]B, 0, len(lista))
	for _, item := range lista {
		resultado = append(resultado, f(item))
	}
	return resultado
}

func Reduzir[T, A any](lista []T, inicio A, f func(A, T) A) A {
	acumulado := inicio
	for _, item := range lista {
		acumulado = f(acumulado, item)
	}
	return acumulado
}

func main() {
	palavras := Filtrar([]string{"go", "", "vim", "linux"}, func(s string) bool { return s != "" })
	fmt.Println(palavras)
	tamanhos := Mapear(palavras, func(s string) int { return len(s) })
	fmt.Println(tamanhos)
	fmt.Println(Reduzir(tamanhos, 0, func(a, n int) int { return a + n }))
}

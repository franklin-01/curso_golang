package main

import (
	"cmp"
	"fmt"
	"strings"
)

type Numero interface {
	~int | ~int64 | ~float64
}

type Dinheiro int

func Somar[T Numero](valores []T) T {
	var soma T
	for _, v := range valores {
		soma += v
	}
	return soma
}

func Maior[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Mapear[A, B any](lista []A, f func(A) B) []B {
	resultado := make([]B, 0, len(lista))
	for _, item := range lista {
		resultado = append(resultado, f(item))
	}
	return resultado
}

// Par guarda dois valores de tipos quaisquer.
type Par[A, B any] struct {
	Primeiro A
	Segundo  B
}

func main() {
	fmt.Println(Somar([]int{1, 2, 3}), Somar([]Dinheiro{100, 250}), Somar([]float64{0.5, 1}))
	fmt.Println(Maior(3, 7), Maior("ana", "bia"))
	fmt.Println(Mapear([]string{"go", "bom"}, strings.ToUpper))
	fmt.Println(Mapear([]string{"go", "bom"}, func(s string) int { return len(s) }))
	p := Par[string, int]{Primeiro: "idade", Segundo: 30}
	fmt.Printf("%+v\n", p)
}

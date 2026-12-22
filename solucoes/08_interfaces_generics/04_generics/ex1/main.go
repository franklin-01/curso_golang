package main

import (
	"cmp"
	"fmt"
)

func Menor[T cmp.Ordered](lista []T) (T, bool) {
	if len(lista) == 0 {
		var zero T
		return zero, false
	}
	menor := lista[0]
	for _, v := range lista {
		if v < menor {
			menor = v
		}
	}
	return menor, true
}

func main() {
	fmt.Println(Menor([]int{5, 2, 9}))
	fmt.Println(Menor([]string{"rui", "ana"}))
	fmt.Println(Menor([]float64{2.5, 0.5}))
}

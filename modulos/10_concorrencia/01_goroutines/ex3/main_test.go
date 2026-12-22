package main

import "testing"

func TestSomarEmPartes(t *testing.T) {
	var lista []int
	soma := 0
	for i := range 11 {
		for _, partes := range []int{-1, 0, 1, 2, 3, 10, 11, 50} {
			if r := SomarEmPartes(lista, partes); r != soma {
				t.Errorf("com %d numeros e %d partes, a soma deu %d; o certo e %d", len(lista), partes, r, soma)
			}
		}
		lista = append(lista, i*i+1)
		soma += i*i + 1
	}
}

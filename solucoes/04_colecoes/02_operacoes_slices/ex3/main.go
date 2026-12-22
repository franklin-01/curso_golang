package main

import (
	"fmt"
	"slices"
)

func adicionar(lista []string, nome string) ([]string, bool) {
	if slices.Contains(lista, nome) {
		return lista, false
	}
	return append(lista, nome), true
}

func remover(lista []string, nome string) ([]string, bool) {
	i := slices.Index(lista, nome)
	if i == -1 {
		return lista, false
	}
	var nova []string
	nova = append(nova, lista[:i]...)
	nova = append(nova, lista[i+1:]...)
	return nova, true
}

func main() {
	var lista []string
	var ok bool

	for _, nome := range []string{"Ana", "Rui", "Ana", "Bia"} {
		lista, ok = adicionar(lista, nome)
		if !ok {
			fmt.Println(nome, "ja esta na lista")
		}
	}
	for _, nome := range []string{"Rui", "Leo"} {
		lista, ok = remover(lista, nome)
		if !ok {
			fmt.Println(nome, "nao esta na lista")
		}
	}
	fmt.Println("Convidados:", lista)
}

package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Filme struct {
	Titulo string
	Ano    int
	Nota   float64
}

func melhores(filmes []Filme, minimo float64) []Filme {
	var lista []Filme
	for _, f := range filmes {
		if f.Nota >= minimo {
			lista = append(lista, f)
		}
	}
	return lista
}

func main() {
	filmes := []Filme{
		{Titulo: "A Viagem", Ano: 2012, Nota: 7.4},
		{Titulo: "O Mar", Ano: 1998, Nota: 8.9},
		{Titulo: "Neblina", Ano: 2020, Nota: 5.1},
	}
	filmes = append(filmes, Filme{Titulo: "Luz", Ano: 2005, Nota: 8.1})

	slices.SortFunc(filmes, func(a, b Filme) int {
		return cmp.Compare(b.Nota, a.Nota) // maior nota primeiro
	})
	for _, f := range melhores(filmes, 7) {
		fmt.Printf("%-10s %d  %.1f\n", f.Titulo, f.Ano, f.Nota)
	}
	fmt.Printf("%+v\n", filmes[0])
}

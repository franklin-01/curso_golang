package main

import (
	"fmt"
	"slices"
	"strings"
)

type Pessoa struct {
	Nome  string
	Idade int
}

func porIdade(lista []Pessoa) []Pessoa {
	copia := slices.Clone(lista)
	slices.SortFunc(copia, func(a, b Pessoa) int {
		if a.Idade != b.Idade {
			return a.Idade - b.Idade
		}
		return strings.Compare(a.Nome, b.Nome)
	})
	return copia
}

func adultos(lista []Pessoa) []Pessoa {
	var resultado []Pessoa
	for _, p := range lista {
		if p.Idade >= 18 {
			resultado = append(resultado, p)
		}
	}
	return resultado
}

func aniversario(lista []Pessoa, nome string) bool {
	for i := range lista {
		if lista[i].Nome == nome {
			lista[i].Idade++
			return true
		}
	}
	return false
}

func main() {
	equipe := []Pessoa{{"Rui", 30}, {"Ana", 17}, {"Bia", 22}}
	for _, nome := range []string{"Ana", "Leo"} {
		if !aniversario(equipe, nome) {
			fmt.Println(nome, "nao encontrado")
		}
	}
	for _, p := range porIdade(equipe) {
		fmt.Println(p.Nome, p.Idade)
	}
	fmt.Println("Adultos:", len(adultos(equipe)))
}

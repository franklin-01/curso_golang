package main

import "fmt"

const mediaMinima = 7
const mediaRecuperacao = 5

func media(a, b, c float64) float64 {
	return (a + b + c) / 3
}

func situacao(m float64) string {
	switch {
	case m >= mediaMinima:
		return "aprovado"
	case m >= mediaRecuperacao:
		return "recuperacao"
	default:
		return "reprovado"
	}
}

func atender(nome string) float64 {
	var a, b, c float64
	fmt.Printf("Notas de %s: ", nome)
	fmt.Scan(&a, &b, &c)
	m := media(a, b, c)
	fmt.Printf("%s: %.1f %s\n", nome, m, situacao(m))
	return m
}

func main() {
	ana := atender("Ana")
	rui := atender("Rui")
	bia := atender("Bia")
	fmt.Printf("Media da turma: %.1f\n", media(ana, rui, bia))
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Gasto struct {
	Cidade    string
	Categoria string
	Valor     float64
}

type Resumo struct {
	Quantidade int
	Total      float64
}

func lerGasto(linha string) (Gasto, bool) {
	partes := strings.Split(linha, ";")
	if len(partes) != 3 {
		return Gasto{}, false
	}
	valor, err := strconv.ParseFloat(strings.TrimSpace(partes[2]), 64)
	if err != nil || valor <= 0 {
		return Gasto{}, false
	}
	return Gasto{
		Cidade:    strings.TrimSpace(partes[0]),
		Categoria: strings.TrimSpace(partes[1]),
		Valor:     valor,
	}, true
}

func resumir(gastos []Gasto) map[string]Resumo {
	resumos := make(map[string]Resumo)
	for _, g := range gastos {
		r := resumos[g.Cidade]
		r.Quantidade++
		r.Total += g.Valor
		resumos[g.Cidade] = r
	}
	return resumos
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	var gastos []Gasto
	ignoradas := 0
	for leitor.Scan() {
		g, ok := lerGasto(leitor.Text())
		if !ok {
			ignoradas++
			continue
		}
		gastos = append(gastos, g)
	}

	resumos := resumir(gastos)
	var cidades []string
	for cidade := range resumos {
		cidades = append(cidades, cidade)
	}
	slices.Sort(cidades)
	for _, cidade := range cidades {
		r := resumos[cidade]
		fmt.Printf("%s: %d gastos, total %.2f, media %.2f\n",
			cidade, r.Quantidade, r.Total, r.Total/float64(r.Quantidade))
	}
	fmt.Println("Ignoradas:", ignoradas)
}

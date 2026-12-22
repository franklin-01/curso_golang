package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	totais := make(map[string]float64)
	numero := 0

	for leitor.Scan() {
		numero++
		partes := strings.Split(leitor.Text(), ";")
		if len(partes) != 2 {
			fmt.Printf("Linha %d ignorada: formato invalido\n", numero)
			continue
		}
		valor, err := strconv.ParseFloat(strings.TrimSpace(partes[1]), 64)
		if err != nil {
			fmt.Printf("Linha %d ignorada: valor invalido\n", numero)
			continue
		}
		totais[strings.TrimSpace(partes[0])] += valor
	}

	fmt.Printf("Comida: R$ %.2f\n", totais["comida"])
	fmt.Printf("Transporte: R$ %.2f\n", totais["transporte"])
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func lerVenda(linha string) (produto string, valor float64, ok bool) {
	partes := strings.Split(linha, ";")
	if len(partes) != 3 {
		return "", 0, false
	}
	quantidade, err := strconv.Atoi(strings.TrimSpace(partes[1]))
	if err != nil || quantidade < 1 {
		return "", 0, false
	}
	preco, err := strconv.ParseFloat(strings.TrimSpace(partes[2]), 64)
	if err != nil {
		return "", 0, false
	}
	return strings.TrimSpace(partes[0]), float64(quantidade) * preco, true
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	totais := make(map[string]float64)
	ignoradas := 0
	for leitor.Scan() {
		produto, valor, ok := lerVenda(leitor.Text())
		if !ok {
			ignoradas++
			continue
		}
		totais[produto] += valor
	}

	var produtos []string
	soma := 0.0
	for produto, valor := range totais {
		produtos = append(produtos, produto)
		soma += valor
	}
	slices.Sort(produtos)
	for _, produto := range produtos {
		fmt.Printf("%-12s%10.2f\n", produto, totais[produto])
	}
	fmt.Printf("%-12s%10.2f\n", "Total", soma)
	fmt.Println("Linhas ignoradas:", ignoradas)
}

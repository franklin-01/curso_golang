package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func separarNumeros(linha string) (numeros []int, invalidos []string) {
	for _, parte := range strings.Fields(linha) {
		n, err := strconv.Atoi(parte)
		if err != nil {
			invalidos = append(invalidos, parte)
			continue
		}
		numeros = append(numeros, n)
	}
	return numeros, invalidos
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	var numeros []int
	var invalidos []string
	for leitor.Scan() {
		n, i := separarNumeros(leitor.Text())
		numeros = append(numeros, n...)
		invalidos = append(invalidos, i...)
	}

	soma := 0
	for _, n := range numeros {
		soma += n
	}
	texto := "nenhum"
	if len(invalidos) > 0 {
		texto = strings.Join(invalidos, ", ")
	}
	fmt.Println("Soma:", soma)
	fmt.Println("Numeros:", len(numeros))
	fmt.Println("Invalidos:", texto)
}

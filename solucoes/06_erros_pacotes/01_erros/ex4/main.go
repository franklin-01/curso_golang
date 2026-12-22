package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisao por zero")
	}
	return a / b, nil
}

func calcular(linha string) (float64, error) {
	operacoes := map[string]func(a, b float64) (float64, error){
		"+": func(a, b float64) (float64, error) { return a + b, nil },
		"-": func(a, b float64) (float64, error) { return a - b, nil },
		"*": func(a, b float64) (float64, error) { return a * b, nil },
		"/": dividir,
	}

	partes := strings.Fields(linha)
	if len(partes) != 3 {
		return 0, fmt.Errorf("formato invalido: %q", linha)
	}
	a, err := strconv.ParseFloat(partes[0], 64)
	if err != nil {
		return 0, fmt.Errorf("numero invalido: %q", partes[0])
	}
	b, err := strconv.ParseFloat(partes[2], 64)
	if err != nil {
		return 0, fmt.Errorf("numero invalido: %q", partes[2])
	}
	f, ok := operacoes[partes[1]]
	if !ok {
		return 0, fmt.Errorf("operador invalido: %q", partes[1])
	}
	return f(a, b)
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	falhas := 0
	for leitor.Scan() {
		r, err := calcular(leitor.Text())
		if err != nil {
			fmt.Println("Erro:", err)
			falhas++
			continue
		}
		fmt.Printf("%.2f\n", r)
	}
	fmt.Println("Falhas:", falhas)
}

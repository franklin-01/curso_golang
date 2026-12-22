package main

import (
	"errors"
	"fmt"
	"strconv"
)

func lerIdade(texto string) (int, error) {
	if texto == "" {
		return 0, errors.New("idade vazia")
	}
	idade, err := strconv.Atoi(texto)
	if err != nil {
		return 0, fmt.Errorf("nao e um numero: %q", texto)
	}
	if idade < 0 {
		return 0, fmt.Errorf("idade negativa: %d", idade)
	}
	return idade, nil
}

func main() {
	soma := 0
	for i, texto := range []string{"20", "", "abc", "-3", "35"} {
		idade, err := lerIdade(texto)
		if err != nil {
			fmt.Printf("item %d: %v\n", i+1, err)
			continue
		}
		soma += idade
	}
	fmt.Println("Soma das idades validas:", soma)
}

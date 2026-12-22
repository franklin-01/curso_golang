package main

import (
	"errors"
	"fmt"
)

func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisao por zero")
	}
	return a / b, nil
}

func main() {
	for _, b := range []float64{4, 0} {
		r, err := dividir(10, b)
		if err != nil {
			fmt.Println("Erro:", err)
			continue
		}
		fmt.Println(r)
	}
}

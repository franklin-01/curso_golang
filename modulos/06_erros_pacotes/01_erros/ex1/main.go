package main

import "fmt"

func dividir(a, b float64) (float64, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

func main() {
	for _, b := range []float64{4, 0} {
		r, ok := dividir(10, b)
		if !ok {
			fmt.Println("Erro")
			continue
		}
		fmt.Println(r)
	}
}

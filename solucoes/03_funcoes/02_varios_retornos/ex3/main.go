package main

import "fmt"

func dividir(a, b float64) (float64, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

func descrever(a, b float64) string {
	r, ok := dividir(a, b)
	if !ok {
		return fmt.Sprintf("%.2f / %.2f = impossivel", a, b)
	}
	return fmt.Sprintf("%.2f / %.2f = %.2f", a, b, r)
}

func main() {
	var a, b float64
	fmt.Print("Numeros: ")
	fmt.Scan(&a, &b)
	fmt.Println(descrever(a, b))
}

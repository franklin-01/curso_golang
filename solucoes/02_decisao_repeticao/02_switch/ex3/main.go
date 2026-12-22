package main

import "fmt"

func main() {
	var a, b float64
	var op string
	fmt.Print("Conta: ")
	fmt.Scan(&a, &op, &b)

	switch op {
	case "+":
		fmt.Printf("Resultado: %.2f\n", a+b)
	case "-":
		fmt.Printf("Resultado: %.2f\n", a-b)
	case "*":
		fmt.Printf("Resultado: %.2f\n", a*b)
	case "/":
		if b == 0 {
			fmt.Println("Erro: divisao por zero")
		} else {
			fmt.Printf("Resultado: %.2f\n", a/b)
		}
	default:
		fmt.Println("Operador invalido")
	}
}

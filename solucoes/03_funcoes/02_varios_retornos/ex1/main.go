package main

import "fmt"

func dividir(a, b int) (int, int) {
	return a / b, a % b
}

func main() {
	quociente, resto := dividir(17, 5)
	fmt.Println("Quociente:", quociente)
	fmt.Println("Resto:", resto)
}

package main

import "fmt"

func main() {
	a := 17
	b := 5

	fmt.Println("Soma:", a+b)
	fmt.Println("Subtracao:", a-b)
	fmt.Println("Multiplicacao:", a*b)
	fmt.Println("Divisao inteira:", a/b)
	fmt.Println("Resto:", a%b)
	fmt.Println("a maior que b:", a > b)
	fmt.Println("a igual a b:", a == b)
}

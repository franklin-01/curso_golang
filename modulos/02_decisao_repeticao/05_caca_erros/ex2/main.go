package main

import "fmt"

func main() {
	var n int
	fmt.Print("Numero: ")
	fmt.Scan(&n)

	soma := 1
	for i := 1; i < n; i++ {
		soma += i
	}
	fmt.Println("Soma:", soma)
}

package main

import "fmt"

func main() {
	soma := 0
	for {
		var n int
		fmt.Print("Numero: ")
		fmt.Scan(&n)
		soma += n
		break // este break esta no lugar errado
	}
	fmt.Println("Soma:", soma)
}

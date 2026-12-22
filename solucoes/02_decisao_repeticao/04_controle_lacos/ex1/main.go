package main

import "fmt"

func main() {
	soma := 0
	for {
		var n int
		fmt.Print("Numero: ")
		fmt.Scan(&n)
		if n == 0 {
			break
		}
		soma += n
	}
	fmt.Println("Soma:", soma)
}

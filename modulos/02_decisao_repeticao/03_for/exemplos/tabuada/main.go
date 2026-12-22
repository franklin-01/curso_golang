package main

import "fmt"

func main() {
	var n int
	fmt.Print("Tabuada do: ")
	fmt.Scan(&n)

	soma := 0
	for i := 1; i <= 10; i++ {
		fmt.Printf("%2d x %2d = %3d\n", n, i, n*i)
		soma += n * i
	}
	fmt.Println("Soma dos resultados:", soma)

	// Enquanto o numero for maior que 1, divide por 2.
	voltas := 0
	for n > 1 {
		n /= 2
		voltas++
	}
	fmt.Println("Divisoes por 2 ate chegar a 1:", voltas)
}

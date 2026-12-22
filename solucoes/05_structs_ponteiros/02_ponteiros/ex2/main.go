package main

import "fmt"

func trocar(a, b *int) {
	*a, *b = *b, *a
}

func zerar(n *int) bool {
	if n == nil {
		return false
	}
	*n = 0
	return true
}

func main() {
	x, y := 1, 2
	trocar(&x, &y)
	fmt.Println(x, y)
	zerar(&y)
	fmt.Println(x, y)
	fmt.Println("Zerou nil:", zerar(nil))
}

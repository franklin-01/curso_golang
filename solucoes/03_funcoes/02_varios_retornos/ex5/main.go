package main

import (
	"fmt"
	"math"
)

func raizes(a, b, c float64) (x1, x2 float64, quantidade int) {
	if a == 0 {
		return 0, 0, -1
	}
	delta := b*b - 4*a*c
	if delta < 0 {
		return 0, 0, 0
	}
	if delta == 0 {
		x := -b / (2 * a)
		return x, x, 1
	}
	x1 = (-b - math.Sqrt(delta)) / (2 * a)
	x2 = (-b + math.Sqrt(delta)) / (2 * a)
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	return x1, x2, 2
}

func main() {
	var a, b, c float64
	fmt.Print("a, b e c: ")
	fmt.Scan(&a, &b, &c)

	x1, x2, quantidade := raizes(a, b, c)
	switch quantidade {
	case 2:
		fmt.Printf("Raizes: %.2f e %.2f\n", x1, x2)
	case 1:
		fmt.Printf("Raiz: %.2f\n", x1)
	case 0:
		fmt.Println("Nenhuma raiz")
	default:
		fmt.Println("Nao e do segundo grau")
	}
}

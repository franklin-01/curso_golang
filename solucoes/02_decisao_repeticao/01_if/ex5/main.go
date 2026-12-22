package main

import "fmt"

func main() {
	var a, b, c int
	fmt.Print("Lado 1: ")
	fmt.Scan(&a)
	fmt.Print("Lado 2: ")
	fmt.Scan(&b)
	fmt.Print("Lado 3: ")
	fmt.Scan(&c)

	if a < b+c && b < a+c && c < a+b {
		tipo := "escaleno"
		if a == b && b == c {
			tipo = "equilatero"
		} else if a == b || b == c || a == c {
			tipo = "isosceles"
		}

		reto := "nao"
		if a*a+b*b == c*c || a*a+c*c == b*b || b*b+c*c == a*a {
			reto = "sim"
		}

		fmt.Println("Tipo:", tipo)
		fmt.Println("Perimetro:", a+b+c)
		fmt.Println("Retangulo:", reto)
	} else {
		fmt.Println("Nao forma um triangulo")
	}
}

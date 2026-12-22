package main

import "fmt"

func extremos(a, b, c int) (menor, maior int) {
	menor, maior = a, a
	if b < menor {
		menor = b
	}
	if c < menor {
		menor = c
	}
	if b > maior {
		maior = b
	}
	if c > maior {
		maior = c
	}
	return menor, maior
}

func main() {
	var a, b, c int
	fmt.Print("Numeros: ")
	fmt.Scan(&a, &b, &c)

	menor, maior := extremos(a, b, c)
	fmt.Println("Menor:", menor)
	fmt.Println("Maior:", maior)

	_, outro := extremos(1, 2, 3)
	fmt.Println("Maior de 1, 2 e 3:", outro)
}

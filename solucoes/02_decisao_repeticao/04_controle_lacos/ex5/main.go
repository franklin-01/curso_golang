package main

import "fmt"

func main() {
	var limite int
	for {
		fmt.Print("Limite: ")
		fmt.Scan(&limite)
		if limite >= 2 {
			break
		}
		fmt.Println("O limite deve ser 2 ou mais")
	}

	fmt.Println("Primos:")
	quantidade, soma, maior := 0, 0, 0
	for n := 2; n <= limite; n++ {
		primo := true
		for divisor := 2; divisor*divisor <= n; divisor++ {
			if n%divisor == 0 {
				primo = false
				break
			}
		}
		if !primo {
			continue
		}

		quantidade++
		soma += n
		maior = n
		fmt.Printf("%4d", n)
		if quantidade%5 == 0 {
			fmt.Println()
		}
	}
	if quantidade%5 != 0 {
		fmt.Println()
	}

	fmt.Println("Quantidade:", quantidade)
	fmt.Println("Soma:", soma)
	fmt.Println("Maior:", maior)
}

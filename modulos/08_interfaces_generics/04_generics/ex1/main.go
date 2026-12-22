package main

import "fmt"

func menorInt(lista []int) (int, bool) {
	if len(lista) == 0 {
		return 0, false
	}
	menor := lista[0]
	for _, v := range lista {
		if v < menor {
			menor = v
		}
	}
	return menor, true
}

func menorTexto(lista []string) (string, bool) {
	if len(lista) == 0 {
		return "", false
	}
	menor := lista[0]
	for _, v := range lista {
		if v < menor {
			menor = v
		}
	}
	return menor, true
}

func main() {
	fmt.Println(menorInt([]int{5, 2, 9}))
	fmt.Println(menorTexto([]string{"rui", "ana"}))
}

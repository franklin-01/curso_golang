package main

import (
	"fmt"
	"sync"
)

func SomarEmPartes(numeros []int, partes int) int {
	partes = max(partes, 1)
	somas := make([]int, partes)
	var wg sync.WaitGroup
	for p := range partes {
		parte := numeros[len(numeros)*p/partes : len(numeros)*(p+1)/partes]
		wg.Add(1)
		go func() {
			defer wg.Done()
			soma := 0
			for _, n := range parte {
				soma += n
			}
			somas[p] = soma
		}()
	}
	wg.Wait()

	total := 0
	for _, s := range somas {
		total += s
	}
	return total
}

func main() {
	numeros := make([]int, 1000000)
	for i := range numeros {
		numeros[i] = i + 1
	}
	fmt.Println(SomarEmPartes(numeros, 4))
}

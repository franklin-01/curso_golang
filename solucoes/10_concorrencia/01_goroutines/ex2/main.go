package main

import (
	"fmt"
	"sync"
	"time"
)

func Mapear[T, R any](lista []T, f func(T) R) []R {
	resultados := make([]R, len(lista))
	var wg sync.WaitGroup
	for i, item := range lista {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resultados[i] = f(item)
		}()
	}
	wg.Wait()
	return resultados
}

func quadrado(n int) int {
	time.Sleep(100 * time.Millisecond)
	return n * n
}

func main() {
	inicio := time.Now()
	fmt.Println(Mapear([]int{1, 2, 3, 4, 5}, quadrado))
	fmt.Println("Rapido:", time.Since(inicio) < 300*time.Millisecond)
}

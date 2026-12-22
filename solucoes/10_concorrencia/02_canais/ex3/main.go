package main

import (
	"fmt"
	"sync"
	"time"
)

func Processar[T, R any](itens []T, n int, f func(T) R) []R {
	resultados := make([]R, len(itens))
	indices := make(chan int)
	var wg sync.WaitGroup
	for range max(n, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range indices {
				resultados[i] = f(itens[i])
			}
		}()
	}
	for i := range itens {
		indices <- i
	}
	close(indices)
	wg.Wait()
	return resultados
}

func dobro(n int) int {
	time.Sleep(100 * time.Millisecond)
	return n * 2
}

func main() {
	inicio := time.Now()
	fmt.Println(Processar([]int{1, 2, 3, 4, 5, 6}, 3, dobro))
	d := time.Since(inicio)
	fmt.Println("Tempo certo:", d >= 200*time.Millisecond && d < 350*time.Millisecond)
}

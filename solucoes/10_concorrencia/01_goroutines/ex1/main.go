package main

import (
	"fmt"
	"sync"
	"time"
)

func medir(texto string) int {
	time.Sleep(20 * time.Millisecond) // simula um trabalho demorado
	return len(texto)
}

func main() {
	textos := []string{"casa", "computador", "sol"}
	tamanhos := make([]int, len(textos))

	var wg sync.WaitGroup
	for i, texto := range textos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tamanhos[i] = medir(texto)
		}()
	}
	wg.Wait()

	for i, texto := range textos {
		fmt.Printf("%s: %d\n", texto, tamanhos[i])
	}
}

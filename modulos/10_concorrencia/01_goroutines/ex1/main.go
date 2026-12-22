package main

import (
	"fmt"
	"time"
)

func medir(texto string) int {
	time.Sleep(20 * time.Millisecond) // simula um trabalho demorado
	return len(texto)
}

func main() {
	textos := []string{"casa", "computador", "sol"}
	tamanhos := make([]int, len(textos))

	for i, texto := range textos {
		go func() {
			tamanhos[i] = medir(texto)
		}()
	}

	for i, texto := range textos {
		fmt.Printf("%s: %d\n", texto, tamanhos[i])
	}
}

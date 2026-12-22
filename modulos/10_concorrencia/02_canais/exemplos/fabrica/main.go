package main

import (
	"fmt"
	"sync"
	"time"
)

func gerar(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := range n {
			ch <- i + 1
		}
	}()
	return ch
}

// montar usa varios trabalhadores, que pegam pecas do mesmo canal.
func montar(pecas <-chan int, trabalhadores int) <-chan string {
	prontos := make(chan string)
	var wg sync.WaitGroup
	for t := range trabalhadores {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range pecas {
				time.Sleep(50 * time.Millisecond)
				prontos <- fmt.Sprintf("peca %d, montada por %d", p, t)
			}
		}()
	}
	go func() {
		wg.Wait()
		close(prontos)
	}()
	return prontos
}

func main() {
	inicio := time.Now()
	for texto := range montar(gerar(9), 3) {
		fmt.Println(texto)
	}
	fmt.Println("tempo:", time.Since(inicio).Round(10*time.Millisecond))
}

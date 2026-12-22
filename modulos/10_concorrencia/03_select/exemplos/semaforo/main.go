package main

import (
	"fmt"
	"time"
)

func carros(quantos int, intervalo time.Duration) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := range quantos {
			time.Sleep(intervalo)
			ch <- i + 1
		}
	}()
	return ch
}

func main() {
	troca := time.NewTicker(250 * time.Millisecond)
	defer troca.Stop()
	fim := time.After(900 * time.Millisecond)

	verde := true
	fila := carros(100, 100*time.Millisecond)
	for {
		var passagem <-chan int // nil: no vermelho, ninguem passa
		if verde {
			passagem = fila
		}
		select {
		case c := <-passagem:
			fmt.Println("passou o carro", c)
		case <-troca.C:
			verde = !verde
			fmt.Println("verde:", verde)
		case <-fim:
			fmt.Println("fim")
			return
		}
	}
}

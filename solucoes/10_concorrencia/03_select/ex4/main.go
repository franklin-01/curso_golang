package main

import (
	"fmt"
	"time"
)

func Juntar[T any](a, b <-chan T, parar <-chan struct{}) <-chan T {
	saida := make(chan T)
	go func() {
		defer close(saida)
		for a != nil || b != nil {
			var v T
			var ok bool
			select {
			case v, ok = <-a:
				if !ok {
					a = nil // desliga este caso
					continue
				}
			case v, ok = <-b:
				if !ok {
					b = nil
					continue
				}
			case <-parar:
				return
			}
			select {
			case saida <- v:
			case <-parar:
				return
			}
		}
	}()
	return saida
}

func fila(nome string, pessoas int, intervalo time.Duration) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for i := range pessoas {
			time.Sleep(intervalo)
			ch <- fmt.Sprint(nome, " ", i+1)
		}
	}()
	return ch
}

func main() {
	comum := fila("comum", 3, 40*time.Millisecond)
	preferencial := fila("preferencial", 2, 100*time.Millisecond)
	for pessoa := range Juntar(comum, preferencial, nil) {
		fmt.Println(pessoa)
	}
	fmt.Println("fim")
}

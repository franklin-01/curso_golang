package main

import "fmt"

func novaFila(letra string) func() string {
	total := 0
	return func() string {
		total++
		return fmt.Sprintf("%s%03d", letra, total)
	}
}

func main() {
	comum := novaFila("A")
	prioridade := novaFila("P")

	fmt.Println(comum())
	fmt.Println(comum())
	fmt.Println(prioridade())
	fmt.Println(comum())
}

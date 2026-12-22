package main

import "fmt"

func main() {
	dias := []string{"dom", "seg", "ter", "qua", "qui", "sex", "sab"}

	uteis := dias[1:6]
	inicio := dias[:2]
	fim := dias[5:]

	fmt.Println("Dias uteis:", uteis)
	fmt.Println("Inicio:", inicio)
	fmt.Println("Fim:", fim)
}

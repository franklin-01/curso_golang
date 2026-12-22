package main

import "fmt"

func main() {
	dias := []string{"dom", "seg", "ter", "qua", "qui", "sex", "sab"}

	// Troque cada nil por uma fatia de dias.
	var uteis []string = nil
	var inicio []string = nil
	var fim []string = nil

	fmt.Println("Dias uteis:", uteis)
	fmt.Println("Inicio:", inicio)
	fmt.Println("Fim:", fim)
	_ = dias // apague esta linha
}

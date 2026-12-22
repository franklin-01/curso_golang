package main

import (
	"fmt"
	"strings"
)

func main() {
	var nome string
	fmt.Print("Nome: ")
	fmt.Scan(&nome) // troque por um bufio.Scanner

	fmt.Printf("Ola, %s!\n", nome)
	fmt.Println("Partes do nome:", len(strings.Fields(nome)))
}

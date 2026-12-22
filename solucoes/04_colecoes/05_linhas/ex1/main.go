package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	fmt.Print("Nome: ")
	leitor.Scan()
	nome := leitor.Text()

	fmt.Printf("Ola, %s!\n", nome)
	fmt.Println("Partes do nome:", len(strings.Fields(nome)))
}

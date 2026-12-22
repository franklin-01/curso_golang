package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	dados, err := os.ReadFile("poema.txt")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	texto := string(dados)
	fmt.Print(texto)
	fmt.Println("Linhas:", strings.Count(texto, "\n"))
}

package main

import (
	"fmt"
	"os"
)

func main() {
	dados, _ := os.ReadFile("poema.txt")
	fmt.Print(string(dados))
}

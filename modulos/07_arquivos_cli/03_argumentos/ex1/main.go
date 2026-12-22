package main

import (
	"fmt"
	"os"
)

func main() {
	nome := os.Args[1]
	fmt.Printf("Ola, %s!\n", nome)
}

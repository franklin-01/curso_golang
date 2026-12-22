package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Uso: ola NOME")
		os.Exit(2)
	}
	fmt.Printf("Ola, %s!\n", os.Args[1])
}

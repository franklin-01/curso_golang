package main

import (
	"fmt"
	"os"
)

func dias(inicio, fim string) (int, error) {
	// Complete.
	return 0, nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Uso: dias INICIO FIM")
		os.Exit(2)
	}
	n, err := dias(os.Args[1], os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	fmt.Println(n, "dia(s)")
}

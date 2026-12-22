package main

import (
	"fmt"
	"strings"
)

func titulo(texto string) string {
	texto = strings.TrimSpace(texto)
	// Complete os outros passos.
	return texto
}

func main() {
	fmt.Println(titulo("   Cardápio do dia "))
}

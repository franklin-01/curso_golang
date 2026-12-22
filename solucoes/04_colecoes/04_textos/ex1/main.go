package main

import (
	"fmt"
	"strings"
)

func titulo(texto string) string {
	texto = strings.TrimSpace(texto)
	texto = strings.ToUpper(texto)
	return "== " + texto + " =="
}

func main() {
	fmt.Println(titulo("   Cardápio do dia "))
}

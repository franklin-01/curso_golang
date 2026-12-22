package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	// Declare aqui as opcoes n e maiusculas.
	flag.Parse()

	texto := strings.Join(flag.Args(), " ")
	fmt.Println(texto)
}

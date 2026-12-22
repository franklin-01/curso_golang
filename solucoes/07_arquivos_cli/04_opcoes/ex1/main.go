package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	n := flag.Int("n", 1, "quantas vezes mostrar o texto")
	maiusculas := flag.Bool("maiusculas", false, "mostra em maiusculas")
	flag.Parse()

	texto := strings.Join(flag.Args(), " ")
	if *maiusculas {
		texto = strings.ToUpper(texto)
	}
	for range *n {
		fmt.Println(texto)
	}
}

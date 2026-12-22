// O programa relogio mostra uma quantidade de segundos como relogio.
package main

import (
	"fmt"
	"os"
	"strconv"

	"exemplo.com/tempo/internal/formato"
)

func main() {
	// os.Args guarda o que foi digitado depois do nome do programa.
	// O modulo 07 explica os argumentos em detalhes.
	if len(os.Args) != 2 {
		fmt.Println("Uso: relogio SEGUNDOS")
		return
	}
	n, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println(formato.Relogio(n))
}

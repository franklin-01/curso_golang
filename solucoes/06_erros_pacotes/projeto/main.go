// O programa agenda guarda contatos, controlado por comandos.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"exemplo.com/agenda/comandos"
	"exemplo.com/agenda/contatos"
)

func main() {
	agenda := contatos.Nova()
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		if strings.TrimSpace(leitor.Text()) == "sair" {
			break
		}
		resposta, err := comandos.Executar(agenda, leitor.Text())
		if err != nil {
			fmt.Println("Erro:", err)
			continue
		}
		fmt.Println(resposta)
	}
}
